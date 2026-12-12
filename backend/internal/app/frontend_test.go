package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func frontendApp(t *testing.T, mode config.Mode, frontendDir string) *app.App {
	t.Helper()
	dir := t.TempDir()
	application, err := app.New(context.Background(), config.Config{
		Env:             "test",
		Mode:            mode,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "frontend.db") + "?_pragma=foreign_keys(1)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-fqznr-lnqj-vqjvzl-oyhw-lkhhne",
		AdminUsername:   "admin",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
		FrontendDir:     frontendDir,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(func() { _ = application.Close() })
	return application
}

func TestAPIOnlyModeDoesNotServePages(t *testing.T) {
	application := frontendApp(t, config.ModeAPI, "")
	server := httptest.NewServer(application.Engine())
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/missing")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("API 404 = %d", resp.StatusCode)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "not_found" {
		t.Fatalf("API error = %+v", body)
	}

	resp, err = http.Get(server.URL + "/sheep")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("page in API-only mode = %d", resp.StatusCode)
	}
}

func TestStaticFrontendFallbackAndAssetCache(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<title>Sheep Manager</title>"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "assets", "app.js"), []byte("console.log(1)"), 0o640); err != nil {
		t.Fatal(err)
	}

	application := frontendApp(t, config.ModeAll, root)
	server := httptest.NewServer(application.Engine())
	defer server.Close()

	resp, err := http.Get(server.URL + "/sheep/123")
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 64)
	n, _ := resp.Body.Read(body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body[:n]) == "" {
		t.Fatalf("SPA fallback = %d %q", resp.StatusCode, body[:n])
	}

	resp, err = http.Get(server.URL + "/assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("asset = %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := resp.Header.Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q", got)
	}
}
