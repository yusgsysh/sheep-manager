package birth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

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

func TestRejectsBirthBeforeMating(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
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
	beforeMating, err := domain.AddDays(mating, -1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  beforeMating,
		Lambs: []birth.LambInput{
			{Sex: "female", Outcome: "live", CreateProfile: true},
		},
	})
	var validation *birth.ValidationError
	if !errors.As(err, &validation) || validation.Fields["actual_birth_date"] == "" {
		t.Fatalf("birth before mating = %v, want actual_birth_date validation error", err)
	}
	birthCount, err := client.BirthRecord.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if birthCount != 0 {
		t.Fatalf("failed validation persisted %d birth records", birthCount)
	}
	lambCount, err := client.BirthLamb.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if lambCount != 0 {
		t.Fatalf("failed validation persisted %d lambs", lambCount)
	}
	sheepCount, err := client.Sheep.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sheepCount != 1 {
		t.Fatalf("failed validation persisted lamb profiles: sheep rows = %d", sheepCount)
	}
	persisted, err := client.BreedingRecord.Get(ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Status != breedingrecord.StatusConfirmed {
		t.Fatalf("failed validation changed breeding status to %s", persisted.Status)
	}
}

func TestAllowsBirthOnMatingDate(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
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

	detail, err := service.Create(ctx, "", birth.CreateInput{
		BreedingRecordID: record.ID.String(),
		ActualBirthDate:  mating,
		Lambs: []birth.LambInput{
			{Sex: "male", Outcome: "live", CreateProfile: true},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if detail.ActualBirthDate != mating || detail.TotalLambs != 1 || detail.LiveLambs != 1 || len(detail.Lambs) != 1 {
		t.Fatalf("birth detail = %+v", detail)
	}
	if detail.Lambs[0].LambSheep == nil {
		t.Fatalf("lamb profile missing: %+v", detail.Lambs[0])
	}
	profileID, err := uuid.Parse(detail.Lambs[0].LambSheep.ID)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := client.Sheep.Get(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.BirthDate != mating {
		t.Fatalf("lamb birth date = %s, want %s", profile.BirthDate, mating)
	}
	persisted, err := client.BreedingRecord.Get(ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Status != breedingrecord.StatusBirthed {
		t.Fatalf("breeding status = %s, want birthed", persisted.Status)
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
