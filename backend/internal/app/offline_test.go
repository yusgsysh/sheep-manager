package app_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func TestOfflineModeRejectsNonLoopbackOrAPIMode(t *testing.T) {
	dir := t.TempDir()
	base := config.Config{
		Env:             "test",
		Mode:            config.ModeAll,
		Host:            "127.0.0.1",
		Port:            "0",
		DataDir:         dir,
		DatabaseDriver:  "sqlite",
		DatabaseDSN:     "file:" + filepath.Join(dir, "offline.db") + "?_pragma=foreign_keys(1)",
		StorageDriver:   "local",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     strings.Repeat("offline-test-secret-", 3),
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
		OfflineMode:     true,
	}

	public := base
	public.Host = "0.0.0.0"
	if _, err := app.New(context.Background(), public); err == nil || !strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("public offline host error = %v, want loopback rejection", err)
	}

	apiOnly := base
	apiOnly.Mode = config.ModeAPI
	if _, err := app.New(context.Background(), apiOnly); err == nil || !strings.Contains(err.Error(), "SERVER_MODE") {
		t.Fatalf("API-only offline error = %v, want mode rejection", err)
	}
}
