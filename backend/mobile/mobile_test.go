package mobile

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testSecret = "mobile-test-secret-mobile-test-secret-123"

func writeFrontend(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<title>Sheep Manager</title>"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "assets", "app.js"), []byte("console.log('sheep')"), 0o640); err != nil {
		t.Fatal(err)
	}
	return root
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestOfflineMobileLifecycle(t *testing.T) {
	t.Cleanup(func() { _ = Stop() })
	dataDir := t.TempDir()
	frontendDir := writeFrontend(t)

	baseURL, err := start(dataDir, "UTC", testSecret, frontendDir)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "http" || parsed.Hostname() != "127.0.0.1" || parsed.Port() == "" || parsed.Port() == "0" {
		t.Fatalf("unexpected base URL %q", baseURL)
	}

	client := httpClient()

	resp, err := client.Get(baseURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, `"ok"`) {
		t.Fatalf("healthz = %d %s", resp.StatusCode, body)
	}

	resp, err = client.Get(baseURL + "/sheep/123")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, "Sheep Manager") {
		t.Fatalf("frontend page = %d %s", resp.StatusCode, body)
	}

	resp, err = client.Get(baseURL + "/assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, "sheep") {
		t.Fatalf("asset = %d %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}

	resp, err = client.Get(baseURL + "/api/v1/auth/setup")
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Required bool `json:"required"`
		Offline  bool `json:"offline"`
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK {
		t.Fatalf("setup status = %d %s", resp.StatusCode, body)
	} else if err := json.Unmarshal([]byte(body), &status); err != nil {
		t.Fatal(err)
	}
	if status.Required || !status.Offline {
		t.Fatalf("setup status = %+v, want required=false offline=true", status)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/sheep", bytes.NewBufferString(`{"sex":"female","name":"离线羊"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "offline-create-1")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	createBody := readBody(t, resp)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create sheep without token = %d %s", resp.StatusCode, createBody)
	}
	var created struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(createBody), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Name != "离线羊" {
		t.Fatalf("created sheep = %+v", created)
	}

	resp, err = client.Get(baseURL + "/api/v1/sheep")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, "离线羊") {
		t.Fatalf("list sheep = %d %s", resp.StatusCode, body)
	}

	resp, err = client.Get(baseURL + "/api/v1/dashboard/summary")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, `"counts"`) {
		t.Fatalf("dashboard = %d %s", resp.StatusCode, body)
	}

	resp, err = client.Post(baseURL+"/api/v1/auth/login", "application/json", strings.NewReader(`{"username":"local","password":"anything"}`))
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("offline login = %d %s, want 403", resp.StatusCode, body)
	}

	if err := Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if err := Stop(); err != nil {
		t.Fatalf("second stop: %v", err)
	}
	if _, err := client.Get(baseURL + "/healthz"); err == nil {
		t.Fatal("server still reachable after Stop")
	}

	if _, err := os.Stat(filepath.Join(dataDir, "sheep-manager.db")); err != nil {
		t.Fatalf("database file missing: %v", err)
	}
	if info, err := os.Stat(filepath.Join(dataDir, "uploads")); err != nil || !info.IsDir() {
		t.Fatalf("uploads directory missing: %v", err)
	}

	restartedURL, err := start(dataDir, "UTC", testSecret, frontendDir)
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	if restartedURL == baseURL {
		t.Fatalf("expected a fresh ephemeral port, got %q", restartedURL)
	}
	resp, err = client.Get(restartedURL + "/api/v1/sheep")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, resp); resp.StatusCode != http.StatusOK || !strings.Contains(body, "离线羊") {
		t.Fatalf("persisted sheep after restart = %d %s", resp.StatusCode, body)
	}
}

func TestStartRejectsInvalidArguments(t *testing.T) {
	t.Cleanup(func() { _ = Stop() })
	if _, err := Start("", "UTC", testSecret); err == nil {
		t.Fatal("empty data dir accepted")
	}
	if _, err := Start(t.TempDir(), "UTC", "short"); err == nil {
		t.Fatal("short token secret accepted")
	}
	if _, err := Start(t.TempDir(), "Mars/Olympus", testSecret); err == nil {
		t.Fatal("invalid timezone accepted")
	}
}
