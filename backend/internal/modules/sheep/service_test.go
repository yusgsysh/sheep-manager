package sheep_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/auditlog"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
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

func TestSheepDetailAggregatesBirthLambCounts(t *testing.T) {
	ctx := context.Background()
	client, service, _ := newService(t)
	mother, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female"})
	if err != nil {
		t.Fatal(err)
	}
	motherID := mustUUID(t, mother.ID)

	firstBreeding := testutil.Breeding(t, client, motherID, "2026-01-01", "2026-05-28", entBreeding.StatusBirthed)
	firstBirth, err := client.BirthRecord.Create().
		SetBreedingRecordID(firstBreeding.ID).
		SetSheepID(motherID).
		SetActualBirthDate("2026-05-28").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, outcome := range []birthlamb.Outcome{birthlamb.OutcomeLive, birthlamb.OutcomeLive, birthlamb.OutcomeStillborn} {
		if _, err := client.BirthLamb.Create().
			SetBirthRecordID(firstBirth.ID).
			SetSex(birthlamb.SexUnknown).
			SetOutcome(outcome).
			Save(ctx); err != nil {
			t.Fatal(err)
		}
	}

	secondBreeding := testutil.Breeding(t, client, motherID, "2026-07-01", "2026-11-25", entBreeding.StatusBirthed)
	secondBirth, err := client.BirthRecord.Create().
		SetBreedingRecordID(secondBreeding.ID).
		SetSheepID(motherID).
		SetActualBirthDate("2026-11-25").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.BirthLamb.Create().
		SetBirthRecordID(secondBirth.ID).
		SetSex(birthlamb.SexFemale).
		SetOutcome(birthlamb.OutcomeLive).
		Save(ctx); err != nil {
		t.Fatal(err)
	}

	detail, err := service.Get(ctx, mother.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.BirthRecords) != 2 {
		t.Fatalf("birth records = %d, want 2", len(detail.BirthRecords))
	}
	for _, birth := range detail.BirthRecords {
		switch birth.ID {
		case firstBirth.ID.String():
			if birth.TotalLambs != 3 || birth.LiveLambs != 2 || birth.DeadLambs != 1 {
				t.Fatalf("first birth counts = %d/%d/%d", birth.TotalLambs, birth.LiveLambs, birth.DeadLambs)
			}
		case secondBirth.ID.String():
			if birth.TotalLambs != 1 || birth.LiveLambs != 1 || birth.DeadLambs != 0 {
				t.Fatalf("second birth counts = %d/%d/%d", birth.TotalLambs, birth.LiveLambs, birth.DeadLambs)
			}
		default:
			t.Fatalf("unexpected birth %s", birth.ID)
		}
	}
}

func TestCreateAndUpdateRejectOverlongNames(t *testing.T) {
	ctx := context.Background()
	_, service, _ := newService(t)
	_, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female", Name: strings.Repeat("羊", 101)})
	var validation *sheep.ValidationError
	if !errors.As(err, &validation) || validation.Fields["name"] == "" {
		t.Fatalf("Create overlong name = %v, want name validation error", err)
	}

	created, err := service.Create(ctx, "", sheep.CreateInput{Sex: "male", Name: strings.Repeat("a", 100)})
	if err != nil {
		t.Fatalf("Create 100-character name: %v", err)
	}
	// 100 Chinese characters are 300 bytes; the limit is characters, not bytes.
	if _, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female", Name: strings.Repeat("羊", 100)}); err != nil {
		t.Fatalf("Create 100-rune name: %v", err)
	}
	var update sheep.UpdateInput
	if err := json.Unmarshal([]byte(`{"name":"`+strings.Repeat("羊", 100)+`"}`), &update); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Update(ctx, "", created.ID, update); err != nil {
		t.Fatalf("Update 100-rune name: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"name":"`+strings.Repeat("羊", 101)+`"}`), &update); err != nil {
		t.Fatal(err)
	}
	_, err = service.Update(ctx, "", created.ID, update)
	if !errors.As(err, &validation) || validation.Fields["name"] == "" {
		t.Fatalf("Update overlong name = %v, want name validation error", err)
	}
}

func TestLifecycleRequiresForceWithActiveBreeding(t *testing.T) {
	ctx := context.Background()
	client, service, _ := newService(t)
	mother, err := service.Create(ctx, "", sheep.CreateInput{Sex: "female"})
	if err != nil {
		t.Fatal(err)
	}
	motherID := mustUUID(t, mother.ID)
	testutil.Breeding(t, client, motherID, "2026-01-01", "2026-05-28", entBreeding.StatusPendingConfirmation)
	testutil.Breeding(t, client, motherID, "2026-02-01", "2026-06-28", entBreeding.StatusConfirmed)
	testutil.Breeding(t, client, motherID, "2025-01-01", "2025-05-28", entBreeding.StatusNotPregnant)

	_, err = service.ChangeStatus(ctx, "", mother.ID, sheep.StatusInput{Status: "sold"})
	var blocking *sheep.ActiveBreedingError
	if !errors.As(err, &blocking) || len(blocking.Records) != 2 {
		t.Fatalf("without force = %v, want ActiveBreedingError with 2 records", err)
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
	if updated.ActiveBreeding != nil {
		t.Fatalf("archived sheep still has active breeding: %+v", updated.ActiveBreeding)
	}
	if len(updated.BreedingRecords) != 3 {
		t.Fatalf("breeding records = %d, want 3", len(updated.BreedingRecords))
	}
	for _, record := range updated.BreedingRecords {
		if record.Status == string(entBreeding.StatusPendingConfirmation) || record.Status == string(entBreeding.StatusConfirmed) {
			t.Fatalf("unfinished breeding survived forced archive: %+v", record)
		}
	}
	pending, err := client.BreedingRecord.Query().
		Where(entBreeding.StatusIn(entBreeding.StatusPendingConfirmation, entBreeding.StatusConfirmed)).
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending/confirmed breeding after archive = %d", pending)
	}
	cancelledAudits, err := client.AuditLog.Query().Where(auditlog.ActionEQ("breeding.cancel")).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cancelledAudits != 2 {
		t.Fatalf("breeding cancellation audits = %d, want 2", cancelledAudits)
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
