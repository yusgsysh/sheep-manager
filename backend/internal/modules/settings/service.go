// Package settings owns the global business parameters: default gestation
// days, the reminder window and the timezone used to decide "today".
package settings

import (
	"context"
	"fmt"
	"math"
	"strings"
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

// Service caches the settings in memory. Updates hold mu exclusively for the
// whole database transaction and cache refresh, serialising writers and making
// sure readers never observe a committed database value with an older cache.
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

// Update validates and persists new settings, then refreshes the cache. The
// previous value is read through the same transaction as the write so audit
// entries form a reliable chain even when several updates arrive together.
func (s *Service) Update(ctx context.Context, actorID string, in api.Settings) (api.Settings, error) {
	in.Timezone = strings.TrimSpace(in.Timezone)
	fields := map[string]string{}
	if in.DefaultGestationDays < 1 || in.DefaultGestationDays > 365 {
		fields["default_gestation_days"] = "妊娠天数必须在 1 到 365 之间"
	}
	if in.ReminderDaysBefore < 0 || in.ReminderDaysBefore > 60 {
		fields["reminder_days_before"] = "提前提醒天数必须在 0 到 60 之间"
	}
	var loc *time.Location
	if in.Timezone == "" {
		fields["timezone"] = "时区名称不能为空"
	} else if loaded, err := time.LoadLocation(in.Timezone); err != nil {
		fields["timezone"] = "无效的时区名称"
	} else {
		loc = loaded
	}
	if len(fields) > 0 {
		return api.Settings{}, &ValidationError{Fields: fields}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		before, err := upsert(ctx, tx, in, s.snap.Settings)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, actorID, "settings.update", "app_settings", settingKey, toMap(before), toMap(in))
	})
	if err != nil {
		return api.Settings{}, err
	}
	s.snap = Snapshot{Settings: in, Location: loc}
	return in, nil
}

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "settings validation failed" }

func (s *Service) persist(ctx context.Context, tx *ent.Tx, values api.Settings) error {
	if tx != nil {
		_, err := upsert(ctx, tx, values, values)
		return err
	}
	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		_, err := upsert(ctx, tx, values, values)
		return err
	})
}

// upsert saves values and returns the previous persisted settings. Both the
// read and write use tx; callers serialise updates before starting the tx.
func upsert(ctx context.Context, tx *ent.Tx, values, fallback api.Settings) (api.Settings, error) {
	row, err := tx.AppSetting.Query().Where(appsetting.KeyEQ(settingKey)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return api.Settings{}, fmt.Errorf("read settings: %w", err)
	}
	if ent.IsNotFound(err) {
		if _, err := tx.AppSetting.Create().
			SetKey(settingKey).
			SetValue(toMap(values)).
			Save(ctx); err != nil {
			return api.Settings{}, fmt.Errorf("create settings: %w", err)
		}
		return fallback, nil
	}
	before, _, err := decode(row.Value, fallback)
	if err != nil {
		return api.Settings{}, fmt.Errorf("parse stored settings: %w", err)
	}
	if _, err := tx.AppSetting.UpdateOneID(row.ID).
		SetValue(toMap(values)).
		Save(ctx); err != nil {
		return api.Settings{}, fmt.Errorf("update settings: %w", err)
	}
	return before, nil
}

func (s *Service) apply(raw map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	values, loc, err := decode(raw, s.snap.Settings)
	if err != nil {
		return err
	}
	s.snap = Snapshot{Settings: values, Location: loc}
	return nil
}

// decode validates persisted settings. Missing fields retain the fallback for
// compatibility with older rows, while explicitly invalid values (including an
// empty timezone) fail startup instead of silently diverging from the database.
func decode(raw map[string]any, fallback api.Settings) (api.Settings, *time.Location, error) {
	values := fallback
	if v, ok := number(raw["default_gestation_days"]); ok {
		if v < 1 || v > 365 || v != math.Trunc(v) {
			return api.Settings{}, nil, fmt.Errorf("invalid default_gestation_days")
		}
		values.DefaultGestationDays = int(v)
	}
	if v, ok := number(raw["reminder_days_before"]); ok {
		if v < 0 || v > 60 || v != math.Trunc(v) {
			return api.Settings{}, nil, fmt.Errorf("invalid reminder_days_before")
		}
		values.ReminderDaysBefore = int(v)
	}
	timezone := fallback.Timezone
	if rawTimezone, exists := raw["timezone"]; exists {
		value, ok := rawTimezone.(string)
		if !ok {
			return api.Settings{}, nil, fmt.Errorf("invalid timezone")
		}
		timezone = strings.TrimSpace(value)
	}
	if timezone == "" {
		return api.Settings{}, nil, fmt.Errorf("invalid timezone")
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return api.Settings{}, nil, fmt.Errorf("invalid timezone: %w", err)
	}
	values.Timezone = timezone
	return values, loc, nil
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
