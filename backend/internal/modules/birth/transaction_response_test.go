package birth_test

import (
	"context"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestWriteResponsesDoNotReadOutsideTransaction(t *testing.T) {
	ctx := context.Background()
	client, settingsService, driver := testutil.TransactionOnlyClient(t)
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
	driver.RejectOutside.Store(true)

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
