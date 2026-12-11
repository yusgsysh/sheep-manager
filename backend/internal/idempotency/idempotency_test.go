package idempotency

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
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
	engine.POST("/finish-fail", func(c *gin.Context) {
		if _, err := f.db.Exec(`CREATE TRIGGER fail_idempotency_finish BEFORE UPDATE ON idempotency_keys BEGIN SELECT RAISE(FAIL, 'finish failed'); END`); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

func TestFinishFailureDoesNotAcknowledgeSuccessOrAllowDuplicate(t *testing.T) {
	f := newFixture(t)
	first, firstBody := f.post(t, "/finish-fail", "key-1", `{}`)
	if first.StatusCode != http.StatusInternalServerError {
		t.Fatalf("first status = %d: %s", first.StatusCode, firstBody)
	}
	if code := errorCode(t, firstBody); code != "idempotency_error" {
		t.Fatalf("error code = %q", code)
	}
	second, secondBody := f.post(t, "/finish-fail", "key-1", `{}`)
	if second.StatusCode != http.StatusConflict {
		t.Fatalf("retry status = %d: %s", second.StatusCode, secondBody)
	}
	if code := errorCode(t, secondBody); code != "idempotency_in_progress" {
		t.Fatalf("retry error code = %q", code)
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

func TestLegacyOwnerlessStaleKeyIsTakenOver(t *testing.T) {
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

func TestOwnedStaleKeyIsNotTakenOver(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"first"}`
	f.insertKey(t, "key-1", body, time.Now().UTC().Add(-10*time.Minute))
	if _, err := f.db.Exec(`UPDATE idempotency_keys SET owner = 'old-owner' WHERE admin_user_id = ? AND key = ?`, f.adminID, "key-1"); err != nil {
		t.Fatal(err)
	}

	store := New(f.db)
	claimed, replay, err := store.claim(context.Background(), f.adminID, "key-1", "new-owner", http.MethodPost, "/things", requestHash(http.MethodPost, "/things", "application/json", []byte(body)), time.Now().UTC())
	if err != nil || claimed || replay != nil {
		t.Fatalf("owned stale claim = %v, %v, %v", claimed, replay, err)
	}
}

func TestPreviousOwnerCannotFinishOrReleaseKey(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"first"}`
	f.insertKey(t, "key-1", body, time.Now().UTC())
	if _, err := f.db.Exec(`UPDATE idempotency_keys SET owner = 'new-owner' WHERE admin_user_id = ? AND key = ?`, f.adminID, "key-1"); err != nil {
		t.Fatal(err)
	}

	store := New(f.db)
	if err := store.release(context.Background(), f.adminID, "key-1", "old-owner"); err != nil {
		t.Fatal(err)
	}
	if _, found, err := store.load(context.Background(), f.adminID, "key-1"); err != nil || !found {
		t.Fatalf("old owner deleted the new row: found=%v err=%v", found, err)
	}

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	recorder := &responseRecorder{ResponseWriter: ginCtx.Writer}
	recorder.status = http.StatusCreated
	recorder.body.WriteString(`{"owner":"old"}`)
	if err := store.finish(context.Background(), f.adminID, "key-1", "old-owner", recorder); err == nil {
		t.Fatal("old owner was allowed to finish the taken-over key")
	}
	stored, found, err := store.load(context.Background(), f.adminID, "key-1")
	if err != nil || !found || stored.completed {
		t.Fatalf("old owner changed completion: %+v, found=%v err=%v", stored, found, err)
	}

	recorder.body.Reset()
	recorder.body.WriteString(`{"owner":"new"}`)
	if err := store.finish(context.Background(), f.adminID, "key-1", "new-owner", recorder); err != nil {
		t.Fatalf("new owner finish: %v", err)
	}
	stored, found, err = store.load(context.Background(), f.adminID, "key-1")
	if err != nil || !found || !stored.completed || string(stored.body) != `{"owner":"new"}` {
		t.Fatalf("new owner response = %+v, found=%v err=%v", stored, found, err)
	}
}

func (f *fixture) insertKey(t *testing.T, key, body string, createdAt time.Time) {
	t.Helper()
	_, err := f.db.Exec(
		`INSERT INTO idempotency_keys (admin_user_id, key, method, path, request_hash, completed, created_at)
		 VALUES (?, ?, 'POST', '/things', ?, 0, ?)`,
		f.adminID, key, requestHash("POST", "/things", "application/json", []byte(body)), createdAt.Unix(),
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

func multipartBody(t *testing.T, boundary, filename string, content []byte) (string, []byte) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.SetBoundary(boundary); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("photo", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return writer.FormDataContentType(), body.Bytes()
}

func TestRequestHashIgnoresMultipartBoundary(t *testing.T) {
	firstType, firstBody := multipartBody(t, "boundary-one", "IMG_0108.HEIC", []byte("photo bytes"))
	secondType, secondBody := multipartBody(t, "boundary-two", "IMG_0108.HEIC", []byte("photo bytes"))

	if bytes.Equal(firstBody, secondBody) {
		t.Fatal("test bodies should differ only by boundary")
	}
	first := requestHash("POST", "/api/v1/sheep/1/photos", firstType, firstBody)
	second := requestHash("POST", "/api/v1/sheep/1/photos", secondType, secondBody)
	if first != second {
		t.Fatal("the same upload retried with a new boundary changed the request hash")
	}

	_, changed := multipartBody(t, "boundary-two", "IMG_0108.HEIC", []byte("different bytes"))
	if requestHash("POST", "/api/v1/sheep/1/photos", secondType, changed) == first {
		t.Fatal("uploading different content reused the request hash")
	}
	if requestHash("POST", "/api/v1/sheep/1/photos", "application/json", secondBody) == first {
		t.Fatal("a non-multipart body reused the multipart request hash")
	}
}
