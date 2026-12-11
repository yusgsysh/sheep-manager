package birth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestRegisterLitterAtomically(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := birth.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)
	today := settingsService.Today()
	mating, _ := domain.AddDays(today, -20)
	due, _ := domain.DueDate(mating, 147)
	record := testutil.Breeding(t, client, mother.ID, mating, due, breedingrecord.StatusConfirmed)

	detail, err := service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  today,
		Notes:            "顺利",
		Lambs: []birth.LambInput{
			{Sex: "male", Outcome: "live", CreateProfile: true, Name: "小公"},
			{Sex: "female", Outcome: "live"},
			{Sex: "unknown", Outcome: "stillborn"},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if detail.TotalLambs != 3 || detail.LiveLambs != 2 || detail.DeadLambs != 1 {
		t.Fatalf("counts = total %d live %d dead %d", detail.TotalLambs, detail.LiveLambs, detail.DeadLambs)
	}
	if len(detail.Lambs) != 3 {
		t.Fatalf("lambs = %d", len(detail.Lambs))
	}

	updated, err := client.BreedingRecord.Get(ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != breedingrecord.StatusBirthed {
		t.Fatalf("breeding status = %s, want birthed", updated.Status)
	}
	profiles, err := client.Sheep.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profiles != 2 {
		t.Fatalf("sheep rows = %d, want 2 (mother + one profiled lamb)", profiles)
	}

	// The second live lamb can be profiled later.
	var pendingProfile string
	for _, lamb := range detail.Lambs {
		if lamb.Outcome == string(birthlamb.OutcomeLive) && lamb.LambSheep == nil {
			pendingProfile = lamb.ID
			break
		}
	}
	if pendingProfile == "" {
		t.Fatal("expected one live lamb without a profile")
	}
	after, err := service.CreateProfile(ctx, "", detail.ID, pendingProfile, birth.ProfileInput{Name: "后补"})
	if err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if len(after.Lambs) != 3 {
		t.Fatalf("lambs after profile = %d", len(after.Lambs))
	}
	profiles, err = client.Sheep.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profiles != 3 {
		t.Fatalf("sheep rows = %d, want 3", profiles)
	}

	// Registering the same breeding record twice is rejected.
	_, err = service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  today,
		Lambs:            []birth.LambInput{{Sex: "female", Outcome: "live"}},
	})
	if !errors.Is(err, birth.ErrConflict) {
		t.Fatalf("duplicate birth = %v, want conflict", err)
	}
}

func TestStillbornCannotGetProfile(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := birth.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "大花", sheep.SexFemale, sheep.StatusActive)
	today := settingsService.Today()
	mating, _ := domain.AddDays(today, -20)
	due, _ := domain.DueDate(mating, 147)
	record := testutil.Breeding(t, client, mother.ID, mating, due, breedingrecord.StatusPendingConfirmation)

	_, err := service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  today,
		Lambs: []birth.LambInput{
			{Sex: "unknown", Outcome: "stillborn", CreateProfile: true},
		},
	})
	if err == nil {
		t.Fatal("stillborn lambs must not create a profile")
	}
	active, err := client.BreedingRecord.Get(ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if active.Status != breedingrecord.StatusPendingConfirmation {
		t.Fatalf("failed registration changed breeding status to %s", active.Status)
	}
}
