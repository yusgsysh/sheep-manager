// Package settings owns the global business parameters: default gestation
// days, the reminder window and the timezone used to decide "today".
package settings

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/appsetting"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
)

const settingKey = "business"

// Snapshot is an immutable view of the current settings.
type Snapshot struct {
	Settings api.Settings
	Location *time.Location
}

// Service caches the settings in memory. The service runs as a single
// instance, so a cache plus a write-through update is enough.
type Service struct {
	client *ent.Client
	mu     sync.RWMutex
	snap   Snapshot
}

// New loads settings from the database, creating the defaults row on first run.
func New(ctx context.Context, client *ent.Client, cfg config.Config) (*Service, error) {
	s := &Service{client: client}
	s.snap = Snapshot{
		Settings: api.Settings{
			DefaultGestationDays: domain.DefaultGestationDays,
			ReminderDaysBefore:   domain.DefaultReminderDaysBefore,
			Timezone:             cfg.TimezoneName,
		},
		Location: cfg.Timezone,
	}
	row, err := client.AppSetting.Query().Where(appsetting.KeyEQ(settingKey)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	if ent.IsNotFound(err) {
		if err := s.persist(ctx, nil, s.snap.Settings); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err := s.apply(row.Value); err != nil {
		return nil, fmt.Errorf("parse stored settings: %w", err)
	}
	return s, nil
}

// Current returns the cached settings. The returned value is a copy.
func (s *Service) Current() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// Today returns the current calendar date in the configured timezone.
func (s *Service) Today() string {
	return domain.Today(s.Current().Location)
}

// Update validates and persists new settings, then refreshes the cache.
func (s *Service) Update(ctx context.Context, actorID string, in api.Settings) (api.Settings, error) {
	in.Timezone = trimmed(in.Timezone)
	fields := map[string]string{}
	if in.DefaultGestationDays < 1 || in.DefaultGestationDays > 365 {
		fields["default_gestation_days"] = "妊娠天数必须在 1 到 365 之间"
	}
	if in.ReminderDaysBefore < 0 || in.ReminderDaysBefore > 60 {
		fields["reminder_days_before"] = "提前提醒天数必须在 0 到 60 之间"
	}
	loc, err := time.LoadLocation(in.Timezone)
	if err != nil {
		fields["timezone"] = "无效的时区名称"
	}
	if len(fields) > 0 {
		return api.Settings{}, &ValidationError{Fields: fields}
	}

	before := s.Current().Settings
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		if err := upsert(ctx, tx, in); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actorID, "settings.update", "app_settings", settingKey, toMap(before), toMap(in))
	})
	if err != nil {
		return api.Settings{}, err
	}
	s.mu.Lock()
	s.snap = Snapshot{Settings: in, Location: loc}
	s.mu.Unlock()
	return in, nil
}

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "settings validation failed" }

func (s *Service) persist(ctx context.Context, tx *ent.Tx, values api.Settings) error {
	if tx != nil {
		return upsert(ctx, tx, values)
	}
	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		return upsert(ctx, tx, values)
	})
}

func upsert(ctx context.Context, tx *ent.Tx, values api.Settings) error {
	row, err := tx.AppSetting.Query().Where(appsetting.KeyEQ(settingKey)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("read settings: %w", err)
	}
	if ent.IsNotFound(err) {
		if _, err := tx.AppSetting.Create().
			SetKey(settingKey).
			SetValue(toMap(values)).
			Save(ctx); err != nil {
			return fmt.Errorf("create settings: %w", err)
		}
		return nil
	}
	if _, err := tx.AppSetting.UpdateOneID(row.ID).
		SetValue(toMap(values)).
		Save(ctx); err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	return nil
}

func (s *Service) apply(raw map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := s.snap.Settings
	if v, ok := number(raw["default_gestation_days"]); ok && v >= 1 && v <= 365 {
		values.DefaultGestationDays = int(v)
	}
	if v, ok := number(raw["reminder_days_before"]); ok && v >= 0 && v <= 60 {
		values.ReminderDaysBefore = int(v)
	}
	if v, ok := raw["timezone"].(string); ok && v != "" {
		if loc, err := time.LoadLocation(v); err == nil {
			values.Timezone = v
			s.snap.Settings = values
			s.snap.Location = loc
			return nil
		}
	}
	s.snap.Settings = values
	return nil
}

func number(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	}
	return 0, false
}

func toMap(values api.Settings) map[string]any {
	return map[string]any{
		"default_gestation_days": values.DefaultGestationDays,
		"reminder_days_before":   values.ReminderDaysBefore,
		"timezone":               values.Timezone,
	}
}

func trimmed(value string) string {
	for len(value) > 0 && (value[0] == ' ' || value[0] == '\t' || value[0] == '\n') {
		value = value[1:]
	}
	for len(value) > 0 {
		last := value[len(value)-1]
		if last != ' ' && last != '\t' && last != '\n' {
			break
		}
		value = value[:len(value)-1]
	}
	return value
}
