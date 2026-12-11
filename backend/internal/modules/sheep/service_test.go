package sheep_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	entBreeding "github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	entSheep "github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func newService(t *testing.T) (*ent.Client, *sheep.Service, *sheep.PhotoService) {
	client, settingsService := testutil.Client(t)
	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	photos := sheep.NewPhotoService(client, store, 2<<20)
	return client, sheep.NewService(client, settingsService, photos), photos
}

func TestCreateAssignsSequentialCodes(t *testing.T) {
	ctx := context.Background()
	_, service, _ := newService(t)

	first, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female", Name: " 大花 "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if first.SheepCode != "SHEEP-001" || first.Name != "大花" {
		t.Fatalf("first sheep = %s / %q", first.SheepCode, first.Name)
	}
	second, err := service.Create(ctx, "", sheep.CreateInput{Sex: "male"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if second.SheepCode != "SHEEP-002" {
		t.Fatalf("second code = %s, want SHEEP-002", second.SheepCode)
	}
	if second.BirthDate != nil {
		t.Fatalf("birth date should default to nil, got %v", *second.BirthDate)
	}
}

func TestLifecycleRequiresForceWithActiveBreeding(t *testing.T) {
	ctx := context.Background()
	client, service, _ := newService(t)
	mother, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female"})
	if err != nil {
		t.Fatal(err)
	}
	testutil.Breeding(t, client, mustUUID(t, mother.ID), "2026-01-01", "2026-05-28", entBreeding.StatusPendingConfirmation)

	_, err = service.ChangeStatus(ctx, "", mother.ID, sheep.StatusInput{Status: "sold"})
	var blocking *sheep.ActiveBreedingError
	if !errors.As(err, &blocking) || len(blocking.Records) != 1 {
		t.Fatalf("without force = %v, want ActiveBreedingError with 1 record", err)
	}

	updated, err := service.ChangeStatus(ctx, "", mother.ID, sheep.StatusInput{
		Status: "sold", Notes: "已卖出", Force: true,
	})
	if err != nil {
		t.Fatalf("forced ChangeStatus: %v", err)
	}
	if updated.Status != string(entSheep.StatusSold) {
		t.Fatalf("status = %s", updated.Status)
	}
	if len(updated.StatusHistory) != 1 || updated.StatusHistory[0].NewStatus != "sold" {
		t.Fatalf("status history = %+v", updated.StatusHistory)
	}

	active, total, err := service.List(ctx, sheep.ListParams{Status: "active", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(active) != 0 {
		t.Fatalf("sold sheep still in active list: total=%d", total)
	}
	archived, total, err := service.List(ctx, sheep.ListParams{Status: "sold", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(archived) != 1 {
		t.Fatalf("sold list = %d / %d", total, len(archived))
	}
}

func mustUUID(t *testing.T, value string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(value)
	if err != nil {
		t.Fatalf("parse uuid %q: %v", value, err)
	}
	return id
}
