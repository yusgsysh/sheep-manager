package sheepcode_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/sheepcode"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
	_ "modernc.org/sqlite"
)

func TestSequenceMigrationSeedsExistingCodes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	initSQL, err := os.ReadFile("../../migrations/sqlite/20261211000000_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(initSQL)); err != nil {
		t.Fatalf("apply init schema: %v", err)
	}
	for _, code := range []string{"SHEEP-009", "SHEEP-1000", "SHEEP-99x", "OTHER-9000"} {
		if _, err := db.Exec(`INSERT INTO sheep (id, sheep_code, sex, status, created_at, updated_at)
			VALUES (?, ?, 'female', 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, code, code); err != nil {
			t.Fatal(err)
		}
	}
	sequenceSQL, err := os.ReadFile("../../migrations/sqlite/20261216000000_sheep_code_sequence.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(sequenceSQL)); err != nil {
		t.Fatalf("apply sequence migration: %v", err)
	}
	var next int64
	if err := db.QueryRow(`SELECT next_value FROM sheep_code_sequences WHERE id = 1`).Scan(&next); err != nil {
		t.Fatal(err)
	}
	if next != 1001 {
		t.Fatalf("seeded next_value = %d, want 1001", next)
	}
}

func TestNextUsesPersistedSequenceWithoutScanningSheep(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	if _, err := client.SheepCodeSequence.UpdateOneID(1).SetNextValue(1001).Save(ctx); err != nil {
		t.Fatal(err)
	}
	// A row inserted outside the allocator must not force the next allocation
	// back into a table scan.
	if _, err := client.Sheep.Create().SetSheepCode("SHEEP-9999").SetSex(sheep.SexFemale).Save(ctx); err != nil {
		t.Fatal(err)
	}
	if first := nextInTx(t, ctx, client); first != "SHEEP-1001" {
		t.Fatalf("first code = %q, want SHEEP-1001", first)
	}
	if second := nextInTx(t, ctx, client); second != "SHEEP-1002" {
		t.Fatalf("second code = %q, want SHEEP-1002", second)
	}
}

func TestNextRollsBackWithSheepInsert(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	first := nextInTx(t, ctx, client)
	if first != "SHEEP-001" {
		t.Fatalf("first code = %q", first)
	}

	err := database.WithTx(ctx, client, func(tx *ent.Tx) error {
		code, err := sheepcode.Next(ctx, tx)
		if err != nil {
			return err
		}
		if code != "SHEEP-002" {
			t.Fatalf("rolled-back transaction code = %q", code)
		}
		if _, err := tx.Sheep.Create().SetSheepCode(code).SetSex(sheep.SexMale).Save(ctx); err != nil {
			return err
		}
		return context.Canceled
	})
	if err == nil {
		t.Fatal("expected transaction rollback")
	}
	if got := nextInTx(t, ctx, client); got != "SHEEP-002" {
		t.Fatalf("code after rollback = %q, want SHEEP-002", got)
	}
}

func nextInTx(t *testing.T, ctx context.Context, client *ent.Client) string {
	t.Helper()
	var code string
	err := database.WithTx(ctx, client, func(tx *ent.Tx) error {
		var err error
		code, err = sheepcode.Next(ctx, tx)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return code
}
