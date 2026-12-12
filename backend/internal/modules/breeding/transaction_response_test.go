package breeding_test

import (
	"context"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/breeding"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestWriteResponsesDoNotReadOutsideTransaction(t *testing.T) {
	ctx := context.Background()
	client, settingsService, driver := testutil.TransactionOnlyClient(t)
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
	driver.RejectOutside.Store(true)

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
