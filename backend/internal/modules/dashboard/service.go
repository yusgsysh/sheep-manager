package dashboard

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

const (
	defaultOverdueLimit = 100
	maxOverdueLimit     = 200
)

// Service builds the home-screen summary and reminders.
type Service struct {
	client   *ent.Client
	settings *settings.Service
}

// NewService builds the dashboard service.
func NewService(client *ent.Client, settingsService *settings.Service) *Service {
	return &Service{client: client, settings: settingsService}
}

// Summary returns statistics, the reminder groups and pending records.
func (s *Service) Summary(ctx context.Context) (api.DashboardSummary, error) {
	snap := s.settings.Current()
	today := domain.Today(snap.Location)
	reminderDays := snap.Settings.ReminderDaysBefore

	counts, err := s.counts(ctx, today)
	if err != nil {
		return api.DashboardSummary{}, err
	}
	groups, overdueTotal, err := s.reminderGroups(ctx, today, reminderDays, defaultOverdueLimit, 0)
	if err != nil {
		return api.DashboardSummary{}, err
	}
	counts.Overdue = overdueTotal
	counts.DueToday = len(groups.Today)
	counts.DueUpcoming = len(groups.Upcoming)

	pending, err := s.pending(ctx, today)
	if err != nil {
		return api.DashboardSummary{}, err
	}

	return api.DashboardSummary{
		Today:     today,
		Settings:  snap.Settings,
		Counts:    counts,
		Reminders: groups,
		Pending:   pending,
	}, nil
}

// Reminders returns only the reminder groups, with the default overdue page.
func (s *Service) Reminders(ctx context.Context) (api.ReminderGroups, error) {
	groups, _, err := s.RemindersPage(ctx, 0, 0)
	return groups, err
}

// RemindersPage returns reminder groups and the total number of overdue records.
// Only overdue records are paginated; today and upcoming remain complete so the
// existing response shape stays useful to clients.
func (s *Service) RemindersPage(ctx context.Context, overdueLimit, overdueOffset int) (api.ReminderGroups, int, error) {
	snap := s.settings.Current()
	return s.reminderGroups(ctx, domain.Today(snap.Location), snap.Settings.ReminderDaysBefore, overdueLimit, overdueOffset)
}

func (s *Service) counts(ctx context.Context, today string) (api.DashboardCounts, error) {
	counts := api.DashboardCounts{}

	// One grouped query replaces the separate status/sex/lamb count queries.
	cutoff, _ := domain.AddDays(today, -180)
	var sheepCounts []struct {
		Status    string `json:"status"`
		Sex       string `json:"sex"`
		Count     int    `json:"count"`
		LambCount int    `json:"lamb_count"`
	}
	if err := s.client.Sheep.Query().
		GroupBy(sheep.FieldStatus, sheep.FieldSex).
		Aggregate(
			ent.As(ent.Count(), "count"),
			ent.As(countCase(fmt.Sprintf("%s IS NOT NULL AND %s >= '%s'", sheep.FieldBirthDate, sheep.FieldBirthDate, cutoff)), "lamb_count"),
		).
		Scan(ctx, &sheepCounts); err != nil {
		return api.DashboardCounts{}, fmt.Errorf("count sheep: %w", err)
	}
	for _, row := range sheepCounts {
		switch sheep.Status(row.Status) {
		case sheep.StatusActive:
			counts.Active += row.Count
			counts.Lambs += row.LambCount
			switch sheep.Sex(row.Sex) {
			case sheep.SexFemale:
				counts.Female += row.Count
			case sheep.SexMale:
				counts.Male += row.Count
			}
		case sheep.StatusSold:
			counts.Sold += row.Count
		case sheep.StatusDeceased:
			counts.Deceased += row.Count
		case sheep.StatusCulled:
			counts.Culled += row.Count
		}
	}
	counts.UnknownSex = counts.Active - counts.Female - counts.Male

	// Breeding lifecycle counts include every record, as before.
	var breedingCounts []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	if err := s.client.BreedingRecord.Query().
		GroupBy(breedingrecord.FieldStatus).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &breedingCounts); err != nil {
		return api.DashboardCounts{}, fmt.Errorf("count breeding records: %w", err)
	}
	for _, row := range breedingCounts {
		switch breedingrecord.Status(row.Status) {
		case breedingrecord.StatusPendingConfirmation:
			counts.PendingBreeding = row.Count
		case breedingrecord.StatusConfirmed:
			counts.Confirmed = row.Count
		}
	}

	monthFirst, monthLast, err := domain.MonthBounds(today[:7])
	if err != nil {
		return api.DashboardCounts{}, err
	}
	dueThisMonth := fmt.Sprintf("%s >= '%s' AND %s <= '%s'", breedingrecord.FieldDueDate, monthFirst, breedingrecord.FieldDueDate, monthLast)

	// Expected births share one aggregate over active owners' open records.
	var activeCounts []struct {
		MonthExpected int `json:"month_expected"`
	}
	if err := s.client.BreedingRecord.Query().
		Where(
			breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			breedingrecord.HasSheepWith(sheep.StatusEQ(sheep.StatusActive)),
		).
		Aggregate(ent.As(countCase(dueThisMonth), "month_expected")).
		Scan(ctx, &activeCounts); err != nil {
		return api.DashboardCounts{}, fmt.Errorf("count active breeding records: %w", err)
	}
	counts.MonthExpected = activeCounts[0].MonthExpected

	var birthCounts []struct {
		Total int `json:"total"`
		Month int `json:"month"`
	}
	if err := s.client.BirthRecord.Query().
		Aggregate(
			ent.As(ent.Count(), "total"),
			ent.As(countCase(fmt.Sprintf("%s >= '%s' AND %s <= '%s'", birthrecord.FieldActualBirthDate, monthFirst, birthrecord.FieldActualBirthDate, monthLast)), "month"),
		).
		Scan(ctx, &birthCounts); err != nil {
		return api.DashboardCounts{}, fmt.Errorf("count births: %w", err)
	}
	counts.TotalBirths = birthCounts[0].Total
	counts.MonthBirths = birthCounts[0].Month

	var lambCounts []struct {
		Total int `json:"total"`
		Live  int `json:"live"`
	}
	if err := s.client.BirthLamb.Query().
		Aggregate(
			ent.As(ent.Count(), "total"),
			ent.As(countCase(fmt.Sprintf("%s = '%s'", birthlamb.FieldOutcome, birthlamb.OutcomeLive)), "live"),
		).
		Scan(ctx, &lambCounts); err != nil {
		return api.DashboardCounts{}, fmt.Errorf("count lambs: %w", err)
	}
	counts.TotalLambs = lambCounts[0].Total
	counts.TotalLive = lambCounts[0].Live
	counts.TotalDead = counts.TotalLambs - counts.TotalLive
	if counts.TotalBirths > 0 {
		counts.AvgLambsPerBirth = float64(counts.TotalLambs) / float64(counts.TotalBirths)
	}
	return counts, nil
}

func (s *Service) reminderGroups(ctx context.Context, today string, reminderDays, overdueLimit, overdueOffset int) (api.ReminderGroups, int, error) {
	if overdueLimit <= 0 {
		overdueLimit = defaultOverdueLimit
	}
	if overdueLimit > maxOverdueLimit {
		overdueLimit = maxOverdueLimit
	}
	if overdueOffset < 0 {
		overdueOffset = 0
	}
	upcomingEnd, _ := domain.AddDays(today, reminderDays)
	groups := api.ReminderGroups{
		Today:    []api.Reminder{},
		Upcoming: []api.Reminder{},
		Overdue:  []api.Reminder{},
	}
	base := func() *ent.BreedingRecordQuery {
		return s.client.BreedingRecord.Query().
			Where(
				breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
				breedingrecord.HasSheepWith(sheep.StatusEQ(sheep.StatusActive)),
			).
			WithSheep(func(q *ent.SheepQuery) {
				q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
					pq.Where(sheepphoto.IsCurrent(true))
				})
			})
	}

	overdueTotal, err := base().Where(breedingrecord.DueDateLT(today)).Count(ctx)
	if err != nil {
		return api.ReminderGroups{}, 0, fmt.Errorf("count overdue reminders: %w", err)
	}
	dueRecords, err := base().
		Where(breedingrecord.DueDateGTE(today), breedingrecord.DueDateLTE(upcomingEnd)).
		Order(ent.Asc(breedingrecord.FieldDueDate), ent.Asc(breedingrecord.FieldID)).
		All(ctx)
	if err != nil {
		return api.ReminderGroups{}, 0, fmt.Errorf("load due reminders: %w", err)
	}
	overdueRecords, err := base().
		Where(breedingrecord.DueDateLT(today)).
		Order(ent.Asc(breedingrecord.FieldDueDate), ent.Asc(breedingrecord.FieldID)).
		Limit(overdueLimit).
		Offset(overdueOffset).
		All(ctx)
	if err != nil {
		return api.ReminderGroups{}, 0, fmt.Errorf("load overdue reminders: %w", err)
	}

	for _, record := range dueRecords {
		item, ok := toReminder(record, today)
		if !ok {
			continue
		}
		if domain.ClassifyDue(today, record.DueDate, reminderDays) == domain.BucketToday {
			groups.Today = append(groups.Today, item)
		} else {
			groups.Upcoming = append(groups.Upcoming, item)
		}
	}
	for _, record := range overdueRecords {
		if item, ok := toReminder(record, today); ok {
			groups.Overdue = append(groups.Overdue, item)
		}
	}
	return groups, overdueTotal, nil
}

func (s *Service) pending(ctx context.Context, today string) ([]api.Reminder, error) {
	rows, err := s.client.BreedingRecord.Query().
		Where(breedingrecord.StatusEQ(breedingrecord.StatusPendingConfirmation)).
		WithSheep(func(q *ent.SheepQuery) {
			q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
				pq.Where(sheepphoto.IsCurrent(true))
			})
		}).
		Order(ent.Desc(breedingrecord.FieldMatingDate), ent.Desc(breedingrecord.FieldID)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load pending records: %w", err)
	}
	out := make([]api.Reminder, 0, len(rows))
	for _, record := range rows {
		if item, ok := toReminder(record, today); ok {
			out = append(out, item)
		}
	}
	return out, nil
}

func toReminder(record *ent.BreedingRecord, today string) (api.Reminder, bool) {
	owner, err := record.Edges.SheepOrErr()
	if err != nil {
		return api.Reminder{}, false
	}
	item := api.Reminder{
		BreedingID: record.ID.String(),
		SheepID:    owner.ID.String(),
		SheepCode:  owner.SheepCode,
		Name:       owner.Name,
		MatingDate: record.MatingDate,
		DueDate:    record.DueDate,
		Status:     string(record.Status),
		DaysUntil:  domain.DaysUntil(today, record.DueDate),
	}
	for _, photo := range owner.Edges.Photos {
		if photo.IsCurrent {
			id := photo.ID.String()
			item.PhotoID = &id
			break
		}
	}
	return item, true
}

// countCase builds a portable conditional count for aggregate-only queries.
// Values interpolated into conditions are internal enum values or dates that
// have already passed domain validation; no request input is included.
func countCase(condition string) ent.AggregateFunc {
	return func(*sql.Selector) string {
		return fmt.Sprintf("COALESCE(SUM(CASE WHEN %s THEN 1 ELSE 0 END), 0)", condition)
	}
}
