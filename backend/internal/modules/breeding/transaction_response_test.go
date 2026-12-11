package breeding_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/breeding"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestWriteResponsesDoNotReadOutsideTransaction(t *testing.T) {
	ctx := context.Background()
	client, settingsService, driver := newTransactionOnlyClient(t)
	service := breeding.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)
	otherMother := testutil.Sheep(t, client, "SHEEP-002", "二花", sheep.SexFemale, sheep.StatusActive)
	mating, err := domain.AddDays(settingsService.Today(), -20)
	if err != nil {
		t.Fatal(err)
	}
	due, err := domain.DueDate(mating, 147)
	if err != nil {
		t.Fatal(err)
	}
	otherRecord := testutil.Breeding(t, client, otherMother.ID, mating, due, breedingrecord.StatusPendingConfirmation)

	// Any response query after a write transaction commits now fails. This
	// catches regressions back to the old commit-then-Get behaviour.
	driver.rejectOutside.Store(true)

	created, warnings, err := service.Create(ctx, "", breeding.CreateInput{
		SheepID:    mother.ID.String(),
		MatingDate: mating,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" || created.Sheep == nil || created.DueDateHistory == nil || len(created.DueDateHistory) != 0 || len(warnings) != 0 {
		t.Fatalf("Create response = %+v, warnings = %v", created, warnings)
	}

	confirmed, err := service.Confirm(ctx, "", created.ID)
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if confirmed.ID != created.ID || confirmed.Status != string(breedingrecord.StatusConfirmed) || confirmed.ConfirmedAt == nil || confirmed.DueDateHistory == nil {
		t.Fatalf("Confirm response = %+v", confirmed)
	}
	reconfirmed, err := service.Confirm(ctx, "", created.ID)
	if err != nil {
		t.Fatalf("idempotent Confirm: %v", err)
	}
	if reconfirmed.ID != created.ID || reconfirmed.Status != string(breedingrecord.StatusConfirmed) {
		t.Fatalf("idempotent Confirm response = %+v", reconfirmed)
	}

	adjustedDue := mating
	adjusted, err := service.AdjustDueDate(ctx, "", created.ID, breeding.AdjustInput{DueDate: adjustedDue, Reason: "校正"})
	if err != nil {
		t.Fatalf("AdjustDueDate: %v", err)
	}
	if adjusted.DueDate != adjustedDue || len(adjusted.DueDateHistory) != 1 || adjusted.DueDateHistory[0].NewDueDate != adjustedDue {
		t.Fatalf("AdjustDueDate response = %+v", adjusted)
	}

	closed, err := service.MarkNotPregnant(ctx, "", created.ID)
	if err != nil {
		t.Fatalf("MarkNotPregnant: %v", err)
	}
	if closed.Status != string(breedingrecord.StatusNotPregnant) || len(closed.DueDateHistory) != 1 {
		t.Fatalf("MarkNotPregnant response = %+v", closed)
	}
	closedAgain, err := service.MarkNotPregnant(ctx, "", created.ID)
	if err != nil {
		t.Fatalf("idempotent MarkNotPregnant: %v", err)
	}
	if closedAgain.ID != created.ID || closedAgain.Status != string(breedingrecord.StatusNotPregnant) || len(closedAgain.DueDateHistory) != 1 {
		t.Fatalf("idempotent MarkNotPregnant response = %+v", closedAgain)
	}
	cancelled, err := service.Cancel(ctx, "", otherRecord.ID.String())
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if cancelled.Status != string(breedingrecord.StatusCancelled) || cancelled.DueDateHistory == nil {
		t.Fatalf("Cancel response = %+v", cancelled)
	}
}

func newTransactionOnlyClient(t *testing.T) (*ent.Client, *settings.Service, *transactionOnlyDriver) {
	t.Helper()
	ctx := context.Background()
	cfg := config.Config{
		Env:          "test",
		DatabaseDSN:  "file:" + filepath.Join(t.TempDir(), "transaction.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate",
		Timezone:     time.UTC,
		TimezoneName: "UTC",
	}
	db, err := sql.Open("sqlite", cfg.DatabaseDSN)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := database.Migrate(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("migrate database: %v", err)
	}
	driver := &transactionOnlyDriver{Driver: entsql.OpenDB(dialect.SQLite, db)}
	client := ent.NewClient(ent.Driver(driver))
	t.Cleanup(func() { _ = client.Close() })
	settingsService, err := settings.New(ctx, client, cfg)
	if err != nil {
		t.Fatalf("init settings: %v", err)
	}
	return client, settingsService, driver
}

var errOutsideTransaction = errors.New("database access outside transaction")

type transactionOnlyDriver struct {
	dialect.Driver
	rejectOutside atomic.Bool
}

func (d *transactionOnlyDriver) Exec(ctx context.Context, query string, args, v any) error {
	if d.rejectOutside.Load() {
		return errOutsideTransaction
	}
	return d.Driver.Exec(ctx, query, args, v)
}

func (d *transactionOnlyDriver) Query(ctx context.Context, query string, args, v any) error {
	if d.rejectOutside.Load() {
		return errOutsideTransaction
	}
	return d.Driver.Query(ctx, query, args, v)
}

func (d *transactionOnlyDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &transactionOnlyTx{Tx: tx}, nil
}

type transactionOnlyTx struct {
	dialect.Tx
}
