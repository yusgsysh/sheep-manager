package calendar

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

// Service builds the breeding calendar.
type Service struct {
	client   *ent.Client
	settings *settings.Service
}

// NewService builds the calendar service.
func NewService(client *ent.Client, settingsService *settings.Service) *Service {
	return &Service{client: client, settings: settingsService}
}

// Month returns due and birth events for one calendar month.
func (s *Service) Month(ctx context.Context, month string) (api.CalendarMonth, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = domain.TodayMonth(s.settings.Current().Location)
	}
	first, last, err := domain.MonthBounds(month)
	if err != nil {
		return api.CalendarMonth{}, &ValidationError{Fields: map[string]string{"month": "月份格式必须为 YYYY-MM"}}
	}
	events := []api.CalendarEvent{}

	breeding, err := s.client.BreedingRecord.Query().
		Where(
			breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			breedingrecord.HasSheepWith(sheep.StatusEQ(sheep.StatusActive)),
			breedingrecord.DueDateGTE(first),
			breedingrecord.DueDateLTE(last),
		).
		WithSheep().
		Order(ent.Asc(breedingrecord.FieldDueDate)).
		All(ctx)
	if err != nil {
		return api.CalendarMonth{}, fmt.Errorf("load due dates: %w", err)
	}
	for _, record := range breeding {
		owner, err := record.Edges.SheepOrErr()
		if err != nil {
			continue
		}
		eventType := "due_confirmed"
		if record.Status == breedingrecord.StatusPendingConfirmation {
			eventType = "due_pending"
		}
		events = append(events, api.CalendarEvent{
			Type:      eventType,
			ID:        record.ID.String(),
			SheepID:   owner.ID.String(),
			SheepCode: owner.SheepCode,
			Name:      owner.Name,
			Status:    string(record.Status),
			Date:      record.DueDate,
		})
	}

	births, err := s.client.BirthRecord.Query().
		Where(birthrecord.ActualBirthDateGTE(first), birthrecord.ActualBirthDateLTE(last)).
		WithSheep().
		Order(ent.Asc(birthrecord.FieldActualBirthDate)).
		All(ctx)
	if err != nil {
		return api.CalendarMonth{}, fmt.Errorf("load births: %w", err)
	}
	for _, record := range births {
		owner, err := record.Edges.SheepOrErr()
		if err != nil {
			continue
		}
		events = append(events, api.CalendarEvent{
			Type:      "birth",
			ID:        record.ID.String(),
			SheepID:   owner.ID.String(),
			SheepCode: owner.SheepCode,
			Name:      owner.Name,
			Date:      record.ActualBirthDate,
		})
	}

	sort.SliceStable(events, func(i, j int) bool {
		if events[i].Date != events[j].Date {
			return events[i].Date < events[j].Date
		}
		if events[i].Type != events[j].Type {
			return events[i].Type < events[j].Type
		}
		return events[i].SheepCode < events[j].SheepCode
	})
	days := map[string][]api.CalendarEvent{}
	for _, event := range events {
		days[event.Date] = append(days[event.Date], event)
	}
	return api.CalendarMonth{Month: month, Days: days}, nil
}

// ValidationError reports a bad month parameter.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }
