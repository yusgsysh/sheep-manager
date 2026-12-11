package settings_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/ent/appsetting"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestUpdateRejectsEmptyTimezone(t *testing.T) {
	ctx := context.Background()
	client, service := testutil.Client(t)
	before := service.Current().Settings

	for _, timezone := range []string{"", " \t\n "} {
		_, err := service.Update(ctx, "", api.Settings{
			DefaultGestationDays: 150,
			ReminderDaysBefore:   7,
			Timezone:             timezone,
		})
		var validation *settings.ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("Update timezone %q error = %v, want validation error", timezone, err)
		}
		if validation.Fields["timezone"] == "" {
			t.Fatalf("Update timezone %q did not report a timezone field error", timezone)
		}
		if got := service.Current().Settings; got != before {
			t.Fatalf("cache changed after rejected timezone %q: %+v", timezone, got)
		}
	}

	row, err := client.AppSetting.Query().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if row.Value["timezone"] != before.Timezone {
		t.Fatalf("stored timezone = %v, want %s", row.Value["timezone"], before.Timezone)
	}
	logs, err := client.AuditLog.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if logs != 0 {
		t.Fatalf("rejected updates wrote %d audit logs", logs)
	}
}

func TestUpdatedTimezoneSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	client, service := testutil.Client(t)
	want := api.Settings{DefaultGestationDays: 151, ReminderDaysBefore: 8, Timezone: "Asia/Shanghai"}
	if _, err := service.Update(ctx, "", want); err != nil {
		t.Fatalf("Update: %v", err)
	}

	restarted, err := settings.New(ctx, client, config.Config{TimezoneName: "UTC", Timezone: time.UTC})
	if err != nil {
		t.Fatalf("restart settings: %v", err)
	}
	if got := restarted.Current().Settings; got != want {
		t.Fatalf("settings after restart = %+v, want %+v", got, want)
	}
	if got := restarted.Current().Location.String(); got != want.Timezone {
		t.Fatalf("location after restart = %q, want %q", got, want.Timezone)
	}
}

func TestConcurrentUpdatesKeepDatabaseCacheAndAuditConsistent(t *testing.T) {
	ctx := context.Background()
	client, service := testutil.Client(t)
	const updates = 24
	start := make(chan struct{})
	errs := make(chan error, updates)
	var wg sync.WaitGroup
	for i := range updates {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := service.Update(ctx, "", api.Settings{
				DefaultGestationDays: 120 + i,
				ReminderDaysBefore:   i % 10,
				Timezone:             "UTC",
			})
			if err != nil {
				errs <- fmt.Errorf("update %d: %w", i, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	row, err := client.AppSetting.Query().Where(appsetting.KeyEQ("business")).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cached := service.Current().Settings
	if got := row.Value["default_gestation_days"]; got != float64(cached.DefaultGestationDays) {
		t.Fatalf("database gestation = %v, cache = %+v", got, cached)
	}
	if got := row.Value["reminder_days_before"]; got != float64(cached.ReminderDaysBefore) {
		t.Fatalf("database reminder days = %v, cache = %+v", got, cached)
	}
	if got := row.Value["timezone"]; got != cached.Timezone {
		t.Fatalf("database timezone = %v, cache = %+v", got, cached)
	}

	logs, err := client.AuditLog.Query().All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != updates {
		t.Fatalf("audit logs = %d, want %d", len(logs), updates)
	}
	// Follow new -> old links backwards from the final value. Every audit old
	// value must be the preceding committed value, independent of timestamps.
	previous := make(map[float64]float64, len(logs))
	for _, log := range logs {
		oldValue, oldOK := log.OldValues["default_gestation_days"].(float64)
		newValue, newOK := log.NewValues["default_gestation_days"].(float64)
		if !oldOK || !newOK {
			t.Fatalf("audit log has non-numeric settings values: old=%v new=%v", log.OldValues, log.NewValues)
		}
		previous[newValue] = oldValue
	}
	current := float64(service.Current().Settings.DefaultGestationDays)
	// Start at the database value and walk backwards to ensure all logs connect.
	seen := 0
	for seen < len(logs) {
		oldValue, ok := previous[current]
		if !ok {
			t.Fatalf("audit chain breaks at gestation %v after %d entries", current, seen)
		}
		current = oldValue
		seen++
	}
	if int(current) != 147 {
		t.Fatalf("audit chain starts at %v, want initial 147", current)
	}
}

func TestUpdateAuditsDatabaseValueInsteadOfStaleCache(t *testing.T) {
	ctx := context.Background()
	client, service := testutil.Client(t)
	row, err := client.AppSetting.Query().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	value := row.Value
	value["reminder_days_before"] = 9
	if _, err := client.AppSetting.UpdateOneID(row.ID).SetValue(value).Save(ctx); err != nil {
		t.Fatal(err)
	}
	if got := service.Current().Settings.ReminderDaysBefore; got == 9 {
		t.Fatal("fixture should leave the in-memory cache stale")
	}

	if _, err := service.Update(ctx, "", api.Settings{
		DefaultGestationDays: 150,
		ReminderDaysBefore:   12,
		Timezone:             "UTC",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	logs, err := client.AuditLog.Query().All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("audit logs = %d, want 1", len(logs))
	}
	if got := logs[0].OldValues["reminder_days_before"]; got != float64(9) {
		t.Fatalf("audit old reminder days = %v, want database value 9", got)
	}
	if got := logs[0].NewValues["reminder_days_before"]; got != float64(12) {
		t.Fatalf("audit new reminder days = %v, want 12", got)
	}
}
