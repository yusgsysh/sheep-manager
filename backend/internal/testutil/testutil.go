// Package testutil provides database and fixture helpers for integration tests.
package testutil

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

// Client opens a fresh SQLite database with migrations applied.
func Client(t *testing.T) (*ent.Client, *settings.Service) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	cfg := config.Config{
		Env:             "test",
		DatabaseDSN:     "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		TokenSecret:     "test-secret-test-secret-test-secret",
	}
	client, _, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
	})
	settingsService, err := settings.New(context.Background(), client, cfg)
	if err != nil {
		t.Fatalf("init settings: %v", err)
	}
	return client, settingsService
}

// Sheep inserts a sheep directly, bypassing the service.
func Sheep(t *testing.T, client *ent.Client, code, name string, sex sheep.Sex, status sheep.Status) *ent.Sheep {
	t.Helper()
	row, err := client.Sheep.Create().
		SetSheepCode(code).
		SetName(name).
		SetSex(sex).
		SetStatus(status).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create sheep %s: %v", code, err)
	}
	return row
}

// Breeding inserts a breeding record directly.
func Breeding(t *testing.T, client *ent.Client, sheepID uuid.UUID, matingDate, dueDate string, status breedingrecord.Status) *ent.BreedingRecord {
	t.Helper()
	row, err := client.BreedingRecord.Create().
		SetSheepID(sheepID).
		SetMatingDate(matingDate).
		SetGestationDays(147).
		SetCalculatedDueDate(dueDate).
		SetDueDate(dueDate).
		SetStatus(status).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create breeding record: %v", err)
	}
	return row
}
