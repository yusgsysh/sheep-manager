package database

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

var (
	tableLiteral  = regexp.MustCompile(`(?s)schema\.Table\{\s*Name:\s*"([^"]+)"`)
	migrationName = regexp.MustCompile(`^(\d{14})_[a-z0-9_]+\.sql$`)
)

func entTableNames(t *testing.T) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "ent", "migrate", "schema.go"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, match := range tableLiteral.FindAllStringSubmatch(string(body), -1) {
		seen[match[1]] = true
	}
	if len(seen) == 0 {
		t.Fatal("no ent tables found; did the generated schema move?")
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func TestMigrationFilesAreVersioned(t *testing.T) {
	files, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no embedded migrations")
	}
	seen := map[string]string{}
	for _, migration := range files {
		match := migrationName.FindStringSubmatch(migration.name)
		if match == nil {
			t.Errorf("%s: expected YYYYMMDDHHMMSS_snake_case.sql", migration.name)
			continue
		}
		if previous, ok := seen[match[1]]; ok {
			t.Errorf("%s and %s share version %s", previous, migration.name, match[1])
		}
		seen[match[1]] = migration.name
	}
}

func TestMigrationsCoverEveryEntTable(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	client, db, err := Open(ctx, config.Config{
		DatabaseDSN: "file:" + filepath.Join(dir, "schema.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	defer db.Close()

	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	actual := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		actual[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	want := map[string]bool{
		"schema_migrations": true,
		"idempotency_keys":  true,
	}
	for _, name := range entTableNames(t) {
		want[name] = true
	}
	for name := range want {
		if !actual[name] {
			t.Errorf("table %s is defined in ent/schema but missing after migrations", name)
		}
	}
	for name := range actual {
		if !want[name] {
			t.Errorf("table %s exists in SQLite but has no ent schema; add the schema or remove the table in a migration", name)
		}
	}
}
