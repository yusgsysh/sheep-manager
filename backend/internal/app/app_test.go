package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gen2brain/h265/heic"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func TestFirstRunSetup(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "setup.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-setup-zpfrnn-rmqc-uzpmab-embr-kzgksa",
		AdminUsername:   "admin",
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

	setupStatus := func() bool {
		t.Helper()
		resp, err := http.Get(server.URL + "/api/v1/auth/setup")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("setup status = %d", resp.StatusCode)
		}
		var status struct {
			Required bool `json:"required"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
			t.Fatal(err)
		}
		return status.Required
	}

	if !setupStatus() {
		t.Fatal("fresh database should require setup")
	}

	postSetup := func(payload string) *http.Response {
		t.Helper()
		resp, err := http.Post(server.URL+"/api/v1/auth/setup", "application/json", strings.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// A password shorter than eight characters is rejected.
	resp := postSetup(`{"username":"owner","password":"short"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short password setup = %d, want 422", resp.StatusCode)
	}
	if !setupStatus() {
		t.Fatal("failed setup must not initialize the account")
	}

	// Public JSON endpoints reject oversized bodies before decoding them.
	resp = postSetup(`{"username":"` + strings.Repeat("x", (1<<20)+1) + `","password":"correct horse battery"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversized setup body = %d, want 400", resp.StatusCode)
	}
	resp, err = http.Post(server.URL+"/api/v1/auth/setup", "multipart/form-data; boundary=review", strings.NewReader(`{"username":"`+strings.Repeat("x", (1<<20)+1)+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversized setup body with multipart content type = %d, want 400", resp.StatusCode)
	}

	// Valid input creates the administrator and signs it in.
	resp = postSetup(`{"username":"owner","password":"correct horse battery"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("setup = %d", resp.StatusCode)
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
		User        struct {
			Username string `json:"username"`
		} `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		t.Fatal(err)
	}
	var refreshCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "sm_refresh" {
			refreshCookie = cookie
		}
	}
	resp.Body.Close()
	if tokens.AccessToken == "" || tokens.User.Username != "owner" {
		t.Fatalf("setup tokens = %+v", tokens)
	}
	if refreshCookie == nil || !refreshCookie.HttpOnly {
		t.Fatal("setup did not set an HttpOnly refresh cookie")
	}

	if setupStatus() {
		t.Fatal("setup should no longer be required after initialization")
	}

	// Setup cannot run twice.
	resp = postSetup(`{"username":"intruder","password":"another password"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("second setup = %d, want 409", resp.StatusCode)
	}

	// The new credentials work on the normal login endpoint.
	resp, err = http.Post(
		server.URL+"/api/v1/auth/login",
		"application/json",
		strings.NewReader(`{"username":"owner","password":"correct horse battery"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login with setup credentials = %d", resp.StatusCode)
	}
}

func TestLogoutRevokesAccessTokenImmediately(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		DatabaseDSN:     "file:" + filepath.Join(dir, "logout.db") + "?_pragma=foreign_keys(1)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-logout-secret-test-logout-secret",
		AdminUsername:   "admin",
		AdminPassword:   "logout-password",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
	}
	application, err := app.New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()
	server := httptest.NewServer(application.Engine())
	defer server.Close()

	loginBody := bytes.NewBufferString(`{"username":"admin","password":"logout-password"}`)
	resp, err := http.Post(server.URL+"/api/v1/auth/login", "application/json", loginBody)
	if err != nil {
		t.Fatal(err)
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		t.Fatal(err)
	}
	var refreshCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "sm_refresh" {
			refreshCookie = cookie
		}
	}
	resp.Body.Close()
	if tokens.AccessToken == "" || refreshCookie == nil {
		t.Fatal("login did not return tokens")
	}

	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/logout", nil)
	req.AddCookie(refreshCookie)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout = %d", resp.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("access token after logout = %d, want 401", resp.StatusCode)
	}
}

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

	// Create a sheep, upload a photo, and read its generated thumbnail.
	createBody, _ := json.Marshal(map[string]string{"sex": "female", "name": "拍照羊"})
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/sheep", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create sheep = %d", res.StatusCode)
	}
	var createdSheep struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&createdSheep); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	// Creating a breeding record always returns warnings as a list, never null.
	matingDate := time.Now().UTC().Format("2006-01-02")
	breedingBody, _ := json.Marshal(map[string]any{
		"sheep_id":       createdSheep.ID,
		"mating_date":    matingDate,
		"gestation_days": 147,
	})
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/breeding", bytes.NewReader(breedingBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	req.Header.Set("Idempotency-Key", "app-test-breeding-1")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create breeding = %d", res.StatusCode)
	}
	var createdBreeding struct {
		Record struct {
			ID string `json:"id"`
		} `json:"record"`
		Warnings json.RawMessage `json:"warnings"`
	}
	if err := json.NewDecoder(res.Body).Decode(&createdBreeding); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if string(createdBreeding.Warnings) != "[]" {
		t.Fatalf("breeding warnings = %s, want []", createdBreeding.Warnings)
	}
	if createdBreeding.Record.ID == "" {
		t.Fatal("breeding record has no id")
	}

	// Retrying the same submission with the same idempotency key replays the
	// stored response instead of creating a second record.
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/breeding", bytes.NewReader(breedingBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	req.Header.Set("Idempotency-Key", "app-test-breeding-1")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("retried breeding = %d", res.StatusCode)
	}
	if res.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatal("retried breeding was not replayed")
	}
	var replayedBreeding struct {
		Record struct {
			ID string `json:"id"`
		} `json:"record"`
	}
	if err := json.NewDecoder(res.Body).Decode(&replayedBreeding); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if replayedBreeding.Record.ID != createdBreeding.Record.ID {
		t.Fatalf("replayed id = %s, want %s", replayedBreeding.Record.ID, createdBreeding.Record.ID)
	}
	status, payload = get("/api/v1/breeding")
	if status != http.StatusOK {
		t.Fatalf("breeding list = %d: %s", status, payload)
	}
	var breedingPage struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(payload, &breedingPage); err != nil {
		t.Fatal(err)
	}
	if breedingPage.Total != 1 {
		t.Fatalf("breeding total = %d, want 1", breedingPage.Total)
	}

	img := image.NewRGBA(image.Rect(0, 0, 600, 400))
	for y := range 400 {
		for x := range 600 {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 90, A: 255})
		}
	}
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, img); err != nil {
		t.Fatal(err)
	}
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, err := writer.CreateFormFile("photo", "photo.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(pngBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/sheep/"+createdSheep.ID+"/photos", &form)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("upload photo = %d", res.StatusCode)
	}
	var photo struct {
		ID             string `json:"id"`
		ThumbnailURL   string `json:"thumbnail_url"`
		ThumbnailWidth int    `json:"thumbnail_width"`
	}
	if err := json.NewDecoder(res.Body).Decode(&photo); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if photo.ThumbnailURL == "" || photo.ThumbnailWidth != 512 {
		t.Fatalf("photo = %+v", photo)
	}

	req, _ = http.NewRequest(http.MethodGet, server.URL+photo.ThumbnailURL, nil)
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	thumbBody := new(bytes.Buffer)
	_, _ = thumbBody.ReadFrom(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("thumbnail = %d", res.StatusCode)
	}
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "image/webp") {
		t.Fatalf("thumbnail content type = %q", res.Header.Get("Content-Type"))
	}
	if http.DetectContentType(thumbBody.Bytes()) != "image/webp" || thumbBody.Len() == 0 {
		t.Fatalf("thumbnail body is not a WebP image (%d bytes)", thumbBody.Len())
	}

	// iPhone HEIC uploads are decoded server-side and keep their original bytes.
	heicImage := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			heicImage.Set(x, y, color.RGBA{R: uint8(x * 3), G: uint8(y * 5), B: 120, A: 255})
		}
	}
	var heicBytes bytes.Buffer
	if err := heic.Encode(&heicBytes, heicImage, heic.EncodeOptions{Quality: 90}); err != nil {
		t.Fatalf("encode HEIC: %v", err)
	}
	form.Reset()
	writer = multipart.NewWriter(&form)
	part, err = writer.CreateFormFile("photo", "IMG_0001.HEIC")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(heicBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/sheep/"+createdSheep.ID+"/photos", &form)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("upload HEIC photo = %d", res.StatusCode)
	}
	var heicPhoto struct {
		URL            string `json:"url"`
		MimeType       string `json:"mime_type"`
		ThumbnailWidth int    `json:"thumbnail_width"`
	}
	if err := json.NewDecoder(res.Body).Decode(&heicPhoto); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if heicPhoto.MimeType != "image/heic" || heicPhoto.ThumbnailWidth != 64 || heicPhoto.URL == "" {
		t.Fatalf("HEIC photo = %+v", heicPhoto)
	}
	req, _ = http.NewRequest(http.MethodGet, server.URL+heicPhoto.URL, nil)
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	originalBody := new(bytes.Buffer)
	_, _ = originalBody.ReadFrom(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/heic" {
		t.Fatalf("HEIC original = %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if !bytes.Equal(originalBody.Bytes(), heicBytes.Bytes()) {
		t.Fatal("HEIC original response differs from uploaded bytes")
	}

	// Refresh rotates the token and returns a new access token.
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/refresh", nil)
	req.AddCookie(refreshCookie)
	res, err = http.DefaultClient.Do(req)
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
