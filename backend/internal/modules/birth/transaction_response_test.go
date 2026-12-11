package birth_test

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
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestWriteResponsesDoNotReadOutsideTransaction(t *testing.T) {
	ctx := context.Background()
	client, settingsService, driver := newTransactionOnlyClient(t)
	service := birth.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)
	mating, err := domain.AddDays(settingsService.Today(), -20)
	if err != nil {
		t.Fatal(err)
	}
	due, err := domain.DueDate(mating, 147)
	if err != nil {
		t.Fatal(err)
	}
	record := testutil.Breeding(t, client, mother.ID, mating, due, breedingrecord.StatusConfirmed)

	// Any response query after a write transaction commits now fails. This
	// catches regressions back to the old commit-then-Get behaviour.
	driver.rejectOutside.Store(true)

	detail, err := service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  settingsService.Today(),
		Lambs: []birth.LambInput{
			{Sex: "male", Outcome: "live", CreateProfile: true},
			{Sex: "female", Outcome: "live"},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if detail.ID == "" || detail.Sheep == nil || detail.TotalLambs != 2 || detail.LiveLambs != 2 || len(detail.Lambs) != 2 {
		t.Fatalf("Create response = %+v", detail)
	}
	var pendingLambID string
	for _, lamb := range detail.Lambs {
		if lamb.LambSheep == nil {
			pendingLambID = lamb.ID
			break
		}
	}
	if pendingLambID == "" {
		t.Fatal("expected one live lamb without a profile")
	}

	after, err := service.CreateProfile(ctx, "", detail.ID, pendingLambID, birth.ProfileInput{Name: "后补"})
	if err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if after.ID != detail.ID || len(after.Lambs) != 2 {
		t.Fatalf("CreateProfile response = %+v", after)
	}
	for _, lamb := range after.Lambs {
		if lamb.LambSheep == nil {
			t.Fatalf("lamb profile still missing: %+v", lamb)
		}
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
