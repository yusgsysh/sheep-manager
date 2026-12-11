package calendar_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/calendar"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestMonthGroupsAndSortsDueAndBirthEvents(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := calendar.NewService(client, settingsService)
	motherB := testutil.Sheep(t, client, "SHEEP-B", "母羊B", sheep.SexFemale, sheep.StatusActive)
	motherA := testutil.Sheep(t, client, "SHEEP-A", "母羊A", sheep.SexFemale, sheep.StatusActive)
	inactive := testutil.Sheep(t, client, "SHEEP-X", "已售", sheep.SexFemale, sheep.StatusSold)

	birthBreeding := testutil.Breeding(t, client, motherB.ID, "2026-04-01", "2026-04-20", breedingrecord.StatusConfirmed)
	if _, err := client.BirthRecord.Create().
		SetBreedingRecordID(birthBreeding.ID).
		SetSheepID(motherB.ID).
		SetActualBirthDate("2026-05-10").
		Save(ctx); err != nil {
		t.Fatal(err)
	}
	testutil.Breeding(t, client, motherB.ID, "2026-03-01", "2026-05-10", breedingrecord.StatusPendingConfirmation)
	testutil.Breeding(t, client, motherA.ID, "2026-03-01", "2026-05-10", breedingrecord.StatusConfirmed)
	testutil.Breeding(t, client, inactive.ID, "2026-03-01", "2026-05-11", breedingrecord.StatusConfirmed)
	testutil.Breeding(t, client, motherA.ID, "2026-03-01", "2026-06-01", breedingrecord.StatusConfirmed)

	month, err := service.Month(ctx, " 2026-05 ")
	if err != nil {
		t.Fatalf("Month: %v", err)
	}
	if month.Month != "2026-05" || len(month.Days) != 1 || len(month.Days["2026-05-10"]) != 3 {
		t.Fatalf("calendar month = %+v", month)
	}
	events := month.Days["2026-05-10"]
	wantTypes := []string{"birth", "due_confirmed", "due_pending"}
	wantCodes := []string{"SHEEP-B", "SHEEP-A", "SHEEP-B"}
	for i, event := range events {
		if event.Type != wantTypes[i] || event.SheepCode != wantCodes[i] || event.Date != "2026-05-10" {
			t.Fatalf("event %d = %+v, want type=%s code=%s", i, event, wantTypes[i], wantCodes[i])
		}
	}
}

func TestMonthDefaultsToCurrentAndReturnsEmptyDays(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := calendar.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "母羊", sheep.SexFemale, sheep.StatusActive)
	today := settingsService.Today()
	testutil.Breeding(t, client, mother.ID, today, today, breedingrecord.StatusConfirmed)

	month, err := service.Month(ctx, "")
	if err != nil {
		t.Fatalf("Month default: %v", err)
	}
	if month.Month != today[:7] || len(month.Days[today]) != 1 {
		t.Fatalf("default calendar month = %+v", month)
	}

	empty, err := service.Month(ctx, "2026-01")
	if err != nil {
		t.Fatalf("Month empty: %v", err)
	}
	if empty.Days == nil || len(empty.Days) != 0 {
		t.Fatalf("empty calendar days = %#v, want non-nil empty map", empty.Days)
	}
}

func TestMonthRejectsInvalidMonth(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := calendar.NewService(client, settingsService)
	for _, month := range []string{"2026-13", "2026-1", "not-a-month", "2026-05-01"} {
		_, err := service.Month(ctx, month)
		var validation *calendar.ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("Month(%q) error = %v, want validation error", month, err)
		}
		if validation.Fields["month"] == "" {
			t.Fatalf("Month(%q) did not report a month field error", month)
		}
	}
}
