package idempotency

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
)

type fixture struct {
	server  *httptest.Server
	db      *sql.DB
	adminID string
	issued  int
	mu      sync.Mutex
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	path := filepath.Join(t.TempDir(), "idempotency.db")
	cfg := config.Config{
		Env:         "test",
		DatabaseDSN: "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate",
	}
	client, db, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	adminID := "11111111-1111-1111-1111-111111111111"
	now := time.Now().UTC()
	if _, err := db.Exec(
		`INSERT INTO admin_users (id, username, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		adminID, "admin", "x", now, now,
	); err != nil {
		t.Fatalf("insert admin: %v", err)
	}

	f := &fixture{db: db, adminID: adminID}
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.Set(auth.ContextAdminID, adminID)
		c.Next()
	})
	engine.Use(New(db).Middleware())
	engine.POST("/things", func(c *gin.Context) {
		n := f.next()
		c.JSON(http.StatusCreated, gin.H{"id": n})
	})
	engine.POST("/flaky", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		if bytes.Contains(body, []byte("fail")) {
			c.JSON(422, gin.H{"error": gin.H{"code": "validation_error", "message": "请求数据校验失败"}})
			return
		}
		n := f.next()
		c.JSON(http.StatusCreated, gin.H{"id": n})
	})
	f.server = httptest.NewServer(engine)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fixture) next() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.issued++
	return f.issued
}

func (f *fixture) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.issued
}

func (f *fixture) post(t *testing.T, path, key, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, f.server.URL+path, bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set(Header, key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, payload
}

func TestReplaysStoredResponse(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"first"}`

	first, firstBody := f.post(t, "/things", "key-1", body)
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first status = %d: %s", first.StatusCode, firstBody)
	}
	if first.Header.Get(ReplayHeader) != "" {
		t.Fatalf("first response must not be marked as replay")
	}

	second, secondBody := f.post(t, "/things", "key-1", body)
	if second.StatusCode != http.StatusCreated {
		t.Fatalf("second status = %d: %s", second.StatusCode, secondBody)
	}
	if second.Header.Get(ReplayHeader) != "true" {
		t.Fatalf("second response is not marked as replay")
	}
	if !bytes.Equal(firstBody, secondBody) {
		t.Fatalf("replayed body = %s, want %s", secondBody, firstBody)
	}
	if f.count() != 1 {
		t.Fatalf("handler ran %d times, want 1", f.count())
	}
}

func TestRejectsKeyReuseWithDifferentRequest(t *testing.T) {
	f := newFixture(t)
	if res, payload := f.post(t, "/things", "key-1", `{"name":"first"}`); res.StatusCode != http.StatusCreated {
		t.Fatalf("first status = %d: %s", res.StatusCode, payload)
	}

	res, payload := f.post(t, "/things", "key-1", `{"name":"second"}`)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("second status = %d: %s", res.StatusCode, payload)
	}
	if code := errorCode(t, payload); code != "idempotency_key_reused" {
		t.Fatalf("error code = %q", code)
	}
	if f.count() != 1 {
		t.Fatalf("handler ran %d times, want 1", f.count())
	}
}

func TestFailedRequestReleasesKey(t *testing.T) {
	f := newFixture(t)
	res, payload := f.post(t, "/flaky", "key-1", `{"fail":true}`)
	if res.StatusCode != 422 {
		t.Fatalf("failed status = %d: %s", res.StatusCode, payload)
	}

	res, payload = f.post(t, "/flaky", "key-1", `{"ok":true}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("retry status = %d: %s", res.StatusCode, payload)
	}
	if f.count() != 1 {
		t.Fatalf("handler ran %d times, want 1", f.count())
	}
}

func TestRequestsWithoutKeyAreNotDeduplicated(t *testing.T) {
	f := newFixture(t)
	if res, payload := f.post(t, "/things", "", `{"name":"first"}`); res.StatusCode != http.StatusCreated {
		t.Fatalf("first status = %d: %s", res.StatusCode, payload)
	}
	if res, payload := f.post(t, "/things", "", `{"name":"first"}`); res.StatusCode != http.StatusCreated {
		t.Fatalf("second status = %d: %s", res.StatusCode, payload)
	}
	if f.count() != 2 {
		t.Fatalf("handler ran %d times, want 2", f.count())
	}
}

func TestInFlightKeyIsRejected(t *testing.T) {
	f := newFixture(t)
	f.insertKey(t, "key-1", `{"name":"first"}`, time.Now().UTC())

	res, payload := f.post(t, "/things", "key-1", `{"name":"first"}`)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d: %s", res.StatusCode, payload)
	}
	if code := errorCode(t, payload); code != "idempotency_in_progress" {
		t.Fatalf("error code = %q", code)
	}
	if f.count() != 0 {
		t.Fatalf("handler ran %d times, want 0", f.count())
	}
}

func TestStaleInFlightKeyIsTakenOver(t *testing.T) {
	f := newFixture(t)
	f.insertKey(t, "key-1", `{"name":"first"}`, time.Now().UTC().Add(-10*time.Minute))

	res, payload := f.post(t, "/things", "key-1", `{"name":"first"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d: %s", res.StatusCode, payload)
	}
	if f.count() != 1 {
		t.Fatalf("handler ran %d times, want 1", f.count())
	}
}

func (f *fixture) insertKey(t *testing.T, key, body string, createdAt time.Time) {
	t.Helper()
	_, err := f.db.Exec(
		`INSERT INTO idempotency_keys (admin_user_id, key, method, path, request_hash, completed, created_at)
		 VALUES (?, ?, 'POST', '/things', ?, 0, ?)`,
		f.adminID, key, requestHash("POST", "/things", []byte(body)), createdAt.Unix(),
	)
	if err != nil {
		t.Fatalf("insert in-flight key: %v", err)
	}
}

func errorCode(t *testing.T, payload []byte) string {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	return envelope.Error.Code
}
