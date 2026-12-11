package dashboard

import (
	"context"
	"fmt"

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
	today := s.settings.Today()
	reminderDays := snap.Settings.ReminderDaysBefore

	counts := api.DashboardCounts{}
	var err error
	if counts.Active, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusActive)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count active sheep: %w", err)
	}
	if counts.Female, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusActive), sheep.SexEQ(sheep.SexFemale)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count female sheep: %w", err)
	}
	if counts.Male, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusActive), sheep.SexEQ(sheep.SexMale)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count male sheep: %w", err)
	}
	counts.UnknownSex = counts.Active - counts.Female - counts.Male
	cutoff, _ := domain.AddDays(today, -180)
	if counts.Lambs, err = s.client.Sheep.Query().
		Where(
			sheep.StatusEQ(sheep.StatusActive),
			sheep.BirthDateNotNil(),
			sheep.BirthDateGTE(cutoff),
		).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count lambs: %w", err)
	}
	if counts.Sold, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusSold)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count sold sheep: %w", err)
	}
	if counts.Deceased, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusDeceased)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count deceased sheep: %w", err)
	}
	if counts.Culled, err = s.client.Sheep.Query().Where(sheep.StatusEQ(sheep.StatusCulled)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count culled sheep: %w", err)
	}

	if counts.PendingBreeding, err = s.client.BreedingRecord.Query().
		Where(breedingrecord.StatusEQ(breedingrecord.StatusPendingConfirmation)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count pending breeding: %w", err)
	}
	if counts.Confirmed, err = s.client.BreedingRecord.Query().
		Where(breedingrecord.StatusEQ(breedingrecord.StatusConfirmed)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count confirmed breeding: %w", err)
	}

	monthFirst, monthLast, err := domain.MonthBounds(today[:7])
	if err != nil {
		return api.DashboardSummary{}, err
	}
	if counts.MonthExpected, err = s.client.BreedingRecord.Query().
		Where(
			breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			breedingrecord.HasSheepWith(sheep.StatusEQ(sheep.StatusActive)),
			breedingrecord.DueDateGTE(monthFirst),
			breedingrecord.DueDateLTE(monthLast),
		).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count expected births: %w", err)
	}
	if counts.MonthBirths, err = s.client.BirthRecord.Query().
		Where(birthrecord.ActualBirthDateGTE(monthFirst), birthrecord.ActualBirthDateLTE(monthLast)).
		Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count month births: %w", err)
	}
	if counts.TotalBirths, err = s.client.BirthRecord.Query().Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count births: %w", err)
	}
	if counts.TotalLambs, err = s.client.BirthLamb.Query().Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count lambs: %w", err)
	}
	if counts.TotalLive, err = s.client.BirthLamb.Query().
		Where(birthlamb.OutcomeEQ(birthlamb.OutcomeLive)).Count(ctx); err != nil {
		return api.DashboardSummary{}, fmt.Errorf("count live lambs: %w", err)
	}
	counts.TotalDead = counts.TotalLambs - counts.TotalLive
	if counts.TotalBirths > 0 {
		counts.AvgLambsPerBirth = float64(counts.TotalLambs) / float64(counts.TotalBirths)
	}

	upcomingEnd, _ := domain.AddDays(today, reminderDays)
	activeRecords, err := s.client.BreedingRecord.Query().
		Where(
			breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			breedingrecord.HasSheepWith(sheep.StatusEQ(sheep.StatusActive)),
			breedingrecord.DueDateLTE(upcomingEnd),
		).
		WithSheep(func(q *ent.SheepQuery) {
			q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
				pq.Where(sheepphoto.IsCurrent(true))
			})
		}).
		Order(ent.Asc(breedingrecord.FieldDueDate)).
		All(ctx)
	if err != nil {
		return api.DashboardSummary{}, fmt.Errorf("load reminders: %w", err)
	}

	groups := api.ReminderGroups{
		Today:    []api.Reminder{},
		Upcoming: []api.Reminder{},
		Overdue:  []api.Reminder{},
	}
	for _, record := range activeRecords {
		owner, err := record.Edges.SheepOrErr()
		if err != nil {
			continue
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
			}
		}
		switch domain.ClassifyDue(today, record.DueDate, reminderDays) {
		case domain.BucketOverdue:
			groups.Overdue = append(groups.Overdue, item)
		case domain.BucketToday:
			groups.Today = append(groups.Today, item)
		default:
			groups.Upcoming = append(groups.Upcoming, item)
		}
	}
	counts.Overdue = len(groups.Overdue)
	counts.DueToday = len(groups.Today)
	counts.DueUpcoming = len(groups.Upcoming)

	pending, err := s.pending(ctx)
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

// Reminders returns only the reminder groups.
func (s *Service) Reminders(ctx context.Context) (api.ReminderGroups, error) {
	summary, err := s.Summary(ctx)
	if err != nil {
		return api.ReminderGroups{}, err
	}
	return summary.Reminders, nil
}

func (s *Service) pending(ctx context.Context) ([]api.Reminder, error) {
	rows, err := s.client.BreedingRecord.Query().
		Where(breedingrecord.StatusEQ(breedingrecord.StatusPendingConfirmation)).
		WithSheep(func(q *ent.SheepQuery) {
			q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
				pq.Where(sheepphoto.IsCurrent(true))
			})
		}).
		Order(ent.Desc(breedingrecord.FieldMatingDate)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load pending records: %w", err)
	}
	today := s.settings.Today()
	out := make([]api.Reminder, 0, len(rows))
	for _, record := range rows {
		owner, err := record.Edges.SheepOrErr()
		if err != nil {
			continue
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
			}
		}
		out = append(out, item)
	}
	return out, nil
}
