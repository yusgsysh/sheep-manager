package breeding_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/breeding"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestCreateConfirmAdjustAndClose(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := breeding.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)

	today := settingsService.Today()
	mating, err := domain.AddDays(today, -10)
	if err != nil {
		t.Fatal(err)
	}
	wantDue, _ := domain.DueDate(mating, 147)

	detail, warnings, err := service.Create(ctx, "", breeding.CreateInput{
		SheepID:       mother.ID.String(),
		MatingDate:    mating,
		GestationDays: intPtr(147),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if detail.DueDate != wantDue {
		t.Fatalf("due date = %s, want %s", detail.DueDate, wantDue)
	}
	if detail.Status != string(breedingrecord.StatusPendingConfirmation) {
		t.Fatalf("status = %s", detail.Status)
	}

	confirmed, err := service.Confirm(ctx, "", detail.ID)
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if confirmed.Status != string(breedingrecord.StatusConfirmed) || confirmed.ConfirmedAt == nil {
		t.Fatalf("confirmed = %+v", confirmed)
	}
	// Confirming twice must be safe.
	if _, err := service.Confirm(ctx, "", detail.ID); err != nil {
		t.Fatalf("idempotent Confirm: %v", err)
	}

	adjusted, err := domain.AddDays(wantDue, 3)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := service.AdjustDueDate(ctx, "", detail.ID, breeding.AdjustInput{DueDate: adjusted, Reason: "观察调整"})
	if err != nil {
		t.Fatalf("AdjustDueDate: %v", err)
	}
	if moved.DueDate != adjusted || !moved.DueDateAdjusted {
		t.Fatalf("adjusted record = %+v", moved)
	}
	if len(moved.DueDateHistory) != 1 || moved.DueDateHistory[0].Reason != "观察调整" {
		t.Fatalf("due date history = %+v", moved.DueDateHistory)
	}

	closed, err := service.MarkNotPregnant(ctx, "", detail.ID)
	if err != nil {
		t.Fatalf("MarkNotPregnant: %v", err)
	}
	if closed.Status != string(breedingrecord.StatusNotPregnant) {
		t.Fatalf("closed status = %s", closed.Status)
	}
	if _, err := service.Cancel(ctx, "", detail.ID); !errors.Is(err, breeding.ErrConflict) {
		t.Fatalf("cancel after closing = %v, want conflict", err)
	}
}

func TestRejectsMalesAndFutureMating(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := breeding.NewService(client, settingsService)
	ram := testutil.Sheep(t, client, "SHEEP-001", "公羊", sheep.SexMale, sheep.StatusActive)

	_, _, err := service.Create(ctx, "", breeding.CreateInput{
		SheepID:    ram.ID.String(),
		MatingDate: settingsService.Today(),
	})
	if err == nil {
		t.Fatal("creating a breeding record for a male should fail")
	}

	ewe := testutil.Sheep(t, client, "SHEEP-002", "母羊", sheep.SexFemale, sheep.StatusActive)
	future, _ := domain.AddDays(settingsService.Today(), 1)
	_, _, err = service.Create(ctx, "", breeding.CreateInput{
		SheepID:    ewe.ID.String(),
		MatingDate: future,
	})
	if err == nil {
		t.Fatal("future mating date should fail")
	}
}

func TestListAndGetIncludeCurrentSheepPhoto(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := breeding.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)
	older := client.SheepPhoto.Create().
		SetSheepID(mother.ID).
		SetStorageKey("older-photo").
		SetMimeType("image/jpeg").
		SetFileSize(100).
		SetIsCurrent(false).
		SetUploadedAt(time.Now()).
		SaveX(ctx)
	current := client.SheepPhoto.Create().
		SetSheepID(mother.ID).
		SetStorageKey("current-photo").
		SetMimeType("image/jpeg").
		SetFileSize(200).
		SetIsCurrent(true).
		SetUploadedAt(time.Now()).
		SaveX(ctx)

	detail, _, err := service.Create(ctx, "", breeding.CreateInput{
		SheepID:    mother.ID.String(),
		MatingDate: settingsService.Today(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	items, total, err := service.List(ctx, breeding.ListParams{Limit: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("List returned total=%d, items=%d, want 1", total, len(items))
	}
	for name, owner := range map[string]*api.SheepRef{
		"detail": detail.Sheep,
		"list":   items[0].Sheep,
	} {
		if owner == nil {
			t.Fatalf("%s: sheep is missing", name)
		}
		if owner.PhotoID == nil || *owner.PhotoID != current.ID.String() {
			t.Fatalf("%s: photo_id = %v, want current photo %s (not older photo %s)", name, owner.PhotoID, current.ID, older.ID)
		}
	}
}

func intPtr(v int) *int { return &v }
