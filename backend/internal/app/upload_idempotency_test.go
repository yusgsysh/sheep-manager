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

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

// TestPhotoUploadRetryReplays reproduces a lost photo upload response: the client
// retries the upload with the same idempotency key, rebuilding the multipart body
// with a fresh boundary. The retry must replay the stored response instead of
// rejecting the key as reused.
func TestPhotoUploadRetryReplays(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "upload.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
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

	resp, err := http.Post(server.URL+"/api/v1/auth/setup", "application/json", strings.NewReader(`{"username":"owner","password":"correct horse battery","device_name":"test"}`))
	if err != nil {
		t.Fatal(err)
	}
	var auth struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/sheep", bytes.NewReader([]byte(`{"sex":"female","name":"羊"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+auth.AccessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var sheep struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&sheep); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := range 300 {
		for x := range 400 {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 90, A: 255})
		}
	}
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, img); err != nil {
		t.Fatal(err)
	}

	upload := func() (*http.Response, error) {
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		part, err := writer.CreateFormFile("photo", "IMG_0108.HEIC")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(pngBytes.Bytes()); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/sheep/"+sheep.ID+"/photos", &form)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+auth.AccessToken)
		req.Header.Set("Idempotency-Key", "upload-retry-key")
		return http.DefaultClient.Do(req)
	}

	first, err := upload()
	if err != nil {
		t.Fatal(err)
	}
	firstBody := new(bytes.Buffer)
	_, _ = firstBody.ReadFrom(first.Body)
	first.Body.Close()
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("upload = %d: %s", first.StatusCode, firstBody)
	}

	retry, err := upload()
	if err != nil {
		t.Fatal(err)
	}
	retryBody := new(bytes.Buffer)
	_, _ = retryBody.ReadFrom(retry.Body)
	retry.Body.Close()
	if retry.StatusCode != http.StatusCreated {
		t.Fatalf("retried upload = %d: %s", retry.StatusCode, retryBody)
	}
	if retry.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatal("retried upload was not replayed")
	}

	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/v1/sheep/"+sheep.ID+"/photos", nil)
	req.Header.Set("Authorization", "Bearer "+auth.AccessToken)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var photos struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&photos); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(photos.Items) != 1 {
		t.Fatalf("photos = %d, want 1", len(photos.Items))
	}
}
