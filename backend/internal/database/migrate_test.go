package database

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func TestMigrateIsIdempotentAndCreatesSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "migration.db")
	cfg := config.Config{
		DatabaseDSN: "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	}
	client, db, err := Open(ctx, cfg)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	defer client.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// A second start must not try to re-apply the migration.
	client2, db2, err := Open(ctx, cfg)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer client2.Close()
	defer db2.Close()

	var applied int
	if err := db2.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	files, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if applied != len(files) {
		t.Fatalf("schema_migrations rows = %d, want %d", applied, len(files))
	}

	rows, err := db2.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	tables := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables[name] = true
	}
	expected := []string{
		"admin_users", "app_settings", "audit_logs", "auth_sessions",
		"birth_lambs", "birth_records", "breeding_records", "due_date_history",
		"idempotency_keys", "sheep", "sheep_photos", "sheep_status_history", "schema_migrations",
	}
	for _, name := range expected {
		if !tables[name] {
			t.Errorf("table %s is missing", name)
		}
	}

	// The thumbnail migration must have added its columns.
	columns, err := db2.QueryContext(ctx, `PRAGMA table_info(sheep_photos)`)
	if err != nil {
		t.Fatal(err)
	}
	defer columns.Close()
	found := map[string]bool{}
	for columns.Next() {
		var (
			cid       int
			name, typ string
			notNull   int
			defaultV  any
			pk        int
		)
		if err := columns.Scan(&cid, &name, &typ, &notNull, &defaultV, &pk); err != nil {
			t.Fatal(err)
		}
		found[name] = true
	}
	for _, name := range []string{"thumbnail_key", "thumbnail_mime_type", "thumbnail_file_size", "thumbnail_width", "thumbnail_height"} {
		if !found[name] {
			t.Errorf("column %s is missing from sheep_photos", name)
		}
	}

	// Foreign keys must be enforced.
	if _, err := db2.ExecContext(ctx,
		`INSERT INTO breeding_records (id, sheep_id, mating_date, gestation_days, calculated_due_date, due_date, created_at, updated_at)
		 VALUES ('x', 'missing', '2026-01-01', 147, '2026-05-28', '2026-05-28', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`); err == nil {
		t.Fatal("insert with a missing sheep bypassed the foreign key")
	}
	// Only one current photo per sheep is allowed.
	if _, err := db2.ExecContext(ctx,
		`INSERT INTO sheep (id, sheep_code, sex, status, created_at, updated_at)
		 VALUES ('s1', 'SHEEP-001', 'female', 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db2.ExecContext(ctx,
		`INSERT INTO sheep_photos (id, sheep_id, storage_key, mime_type, file_size, is_current, uploaded_at)
		 VALUES ('p1', 's1', 'k1', 'image/jpeg', 10, 1, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db2.ExecContext(ctx,
		`INSERT INTO sheep_photos (id, sheep_id, storage_key, mime_type, file_size, is_current, uploaded_at)
		 VALUES ('p2', 's1', 'k2', 'image/jpeg', 10, 1, CURRENT_TIMESTAMP)`); err == nil {
		t.Fatal("two current photos were accepted for one sheep")
	}
}
