package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func TestLoginAndProtectedRoutes(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "app.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-secret-test-secret-test-secret-32",
		AdminUsername:   "admin",
		AdminPassword:   "correct-horse-1",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
	}
	application, err := app.New(context.Background(), cfg)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	defer application.Close()
	server := httptest.NewServer(application.Engine())
	defer server.Close()

	// Health check is public.
	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz = %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Protected routes reject anonymous requests.
	resp, err = http.Get(server.URL + "/api/v1/sheep")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous sheep list = %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	// Login with the bootstrap credentials.
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": "correct-horse-1"})
	resp, err = http.Post(server.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login = %d", resp.StatusCode)
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if tokens.AccessToken == "" {
		t.Fatal("login returned no access token")
	}
	var refreshCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "sm_refresh" {
			refreshCookie = cookie
		}
	}
	if refreshCookie == nil || !refreshCookie.HttpOnly {
		t.Fatal("login did not set an HttpOnly refresh cookie")
	}

	get := func(path string) (int, []byte) {
		req, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(res.Body)
		return res.StatusCode, buf.Bytes()
	}

	status, payload := get("/api/v1/dashboard/summary")
	if status != http.StatusOK {
		t.Fatalf("dashboard = %d: %s", status, payload)
	}
	var summary struct {
		Today  string `json:"today"`
		Counts struct {
			Active int `json:"active"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(payload, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Today == "" || summary.Counts.Active != 0 {
		t.Fatalf("summary = %+v", summary)
	}

	status, payload = get("/api/v1/sheep")
	if status != http.StatusOK {
		t.Fatalf("sheep list = %d: %s", status, payload)
	}

	// Refresh rotates the token and returns a new access token.
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/refresh", nil)
	req.AddCookie(refreshCookie)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("refresh = %d", res.StatusCode)
	}
	var rotated *http.Cookie
	for _, cookie := range res.Cookies() {
		if cookie.Name == "sm_refresh" {
			rotated = cookie
		}
	}
	res.Body.Close()
	if rotated == nil || rotated.Value == refreshCookie.Value {
		t.Fatal("refresh did not rotate the refresh token")
	}

	// The rotated token is accepted on the next refresh.
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/refresh", nil)
	req.AddCookie(rotated)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("second refresh = %d", res.StatusCode)
	}
	res.Body.Close()
}
