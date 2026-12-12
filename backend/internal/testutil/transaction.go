package testutil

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
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

// TransactionOnlyClient opens a migrated database whose driver can be told to
// reject every query outside an ent transaction. Tests use it to prove that a
// mutation builds its response inside the write transaction instead of doing a
// second read after commit.
func TransactionOnlyClient(t *testing.T) (*ent.Client, *settings.Service, *TransactionOnlyDriver) {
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
	driver := &TransactionOnlyDriver{Driver: entsql.OpenDB(dialect.SQLite, db)}
	client := ent.NewClient(ent.Driver(driver))
	t.Cleanup(func() { _ = client.Close() })
	settingsService, err := settings.New(ctx, client, cfg)
	if err != nil {
		t.Fatalf("init settings: %v", err)
	}
	return client, settingsService, driver
}

var errOutsideTransaction = errors.New("database access outside transaction")

// TransactionOnlyDriver rejects Exec and Query while RejectOutside is set.
// Transactions continue to work, so a service can write and build its response
// inside the same transaction.
type TransactionOnlyDriver struct {
	dialect.Driver
	RejectOutside atomic.Bool
}

func (d *TransactionOnlyDriver) Exec(ctx context.Context, query string, args, v any) error {
	if d.RejectOutside.Load() {
		return errOutsideTransaction
	}
	return d.Driver.Exec(ctx, query, args, v)
}

func (d *TransactionOnlyDriver) Query(ctx context.Context, query string, args, v any) error {
	if d.RejectOutside.Load() {
		return errOutsideTransaction
	}
	return d.Driver.Query(ctx, query, args, v)
}

func (d *TransactionOnlyDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &transactionOnlyTx{Tx: tx}, nil
}

type transactionOnlyTx struct {
	dialect.Tx
}
