package birth_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestConcurrentCreateRegistersOneBirth(t *testing.T) {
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

	const attempts = 8
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := service.Create(ctx, "", birth.CreateInput{
				BreedingRecordID: record.ID.String(),
				ActualBirthDate:  settingsService.Today(),
				Lambs: []birth.LambInput{
					{Sex: "male", Outcome: "live"},
					{Sex: "unknown", Outcome: "stillborn"},
				},
			})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	var successes, conflicts int
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, birth.ErrConflict):
			conflicts++
		default:
			t.Errorf("concurrent Create: %v", err)
		}
	}
	if successes != 1 || conflicts != attempts-1 {
		t.Fatalf("concurrent Create successes = %d, conflicts = %d, want 1 and %d", successes, conflicts, attempts-1)
	}

	birthCount, err := client.BirthRecord.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if birthCount != 1 {
		t.Fatalf("birth records = %d, want 1", birthCount)
	}
	lambCount, err := client.BirthLamb.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if lambCount != 2 {
		t.Fatalf("lamb records = %d, want 2", lambCount)
	}
	sheepCount, err := client.Sheep.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sheepCount != 1 {
		t.Fatalf("sheep records = %d, want 1 (mother only)", sheepCount)
	}
	persisted, err := client.BreedingRecord.Get(ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Status != breedingrecord.StatusBirthed {
		t.Fatalf("breeding status = %s, want birthed", persisted.Status)
	}
}
