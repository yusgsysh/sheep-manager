package breeding

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/duedatehistory"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

// ErrNotFound is returned when a breeding record does not exist.
var ErrNotFound = errors.New("breeding record not found")

// ErrConflict is returned for invalid state transitions.
var ErrConflict = errors.New("invalid state transition")

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

// ListParams filters breeding records.
type ListParams struct {
	Status  string
	SheepID string
	Scope   string
	Limit   int
	Offset  int
}

// CreateInput creates a mating record.
type CreateInput struct {
	SheepID       string
	MatingDate    string
	GestationDays *int
	Notes         string
}

// AdjustInput moves the current due date and keeps history.
type AdjustInput struct {
	DueDate string
	Reason  string
}

// Service implements breeding and due-date rules.
type Service struct {
	client   *ent.Client
	settings *settings.Service
	now      func() time.Time
}

// NewService builds the breeding service.
func NewService(client *ent.Client, settingsService *settings.Service) *Service {
	return &Service{client: client, settings: settingsService, now: time.Now}
}

// List returns a filtered page of breeding records.
func (s *Service) List(ctx context.Context, params ListParams) ([]api.BreedingSummary, int, error) {
	today := s.settings.Today()
	reminderDays := s.settings.Current().Settings.ReminderDaysBefore
	query := s.client.BreedingRecord.Query()
	if params.Status != "" {
		query = query.Where(breedingrecord.StatusEQ(breedingrecord.Status(params.Status)))
	}
	if params.SheepID != "" {
		id, err := uuid.Parse(params.SheepID)
		if err != nil {
			return nil, 0, &ValidationError{Fields: map[string]string{"sheep_id": "无效的羊只编号"}}
		}
		query = query.Where(breedingrecord.HasSheepWith(sheep.ID(id)))
	}
	if params.Scope == "active" {
		query = query.Where(breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count breeding records: %w", err)
	}

	order := ent.Desc(breedingrecord.FieldCreatedAt)
	if params.Scope == "active" {
		order = ent.Asc(breedingrecord.FieldDueDate)
	}
	rows, err := query.
		WithSheep(withCurrentPhoto).
		Order(order).
		Limit(params.Limit).
		Offset(params.Offset).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list breeding records: %w", err)
	}
	out := make([]api.BreedingSummary, 0, len(rows))
	for _, row := range rows {
		item := toSummary(row, today, reminderDays)
		if owner, err := row.Edges.SheepOrErr(); err == nil {
			item.Sheep = toSheepRef(owner)
		}
		out = append(out, item)
	}
	return out, total, nil
}

// Get returns one breeding record with due-date history and its birth.
func (s *Service) Get(ctx context.Context, id string) (api.BreedingDetail, error) {
	return s.get(ctx, s.client, id)
}

// get builds the complete response through client so write operations can use
// the transaction-bound client before their transaction commits.
func (s *Service) get(ctx context.Context, client *ent.Client, id string) (api.BreedingDetail, error) {
	record, err := s.load(ctx, client, id)
	if err != nil {
		return api.BreedingDetail{}, err
	}
	today := s.settings.Today()
	reminderDays := s.settings.Current().Settings.ReminderDaysBefore
	detail := api.BreedingDetail{
		BreedingSummary: toSummary(record, today, reminderDays),
		DueDateHistory:  []api.DueDateChange{},
	}
	if owner, err := record.Edges.SheepOrErr(); err == nil {
		detail.Sheep = toSheepRef(owner)
	}
	history, err := client.DueDateHistory.Query().
		Where(duedatehistory.HasBreedingRecordWith(breedingrecord.ID(record.ID))).
		Order(ent.Desc(duedatehistory.FieldChangedAt)).
		All(ctx)
	if err != nil {
		return api.BreedingDetail{}, fmt.Errorf("load due date history: %w", err)
	}
	for _, change := range history {
		detail.DueDateHistory = append(detail.DueDateHistory, api.DueDateChange{
			OldDueDate: change.OldDueDate,
			NewDueDate: change.NewDueDate,
			Reason:     change.Reason,
			ChangedAt:  change.ChangedAt.UTC(),
		})
	}
	birth, err := client.BirthRecord.Query().
		Where(birthrecord.HasBreedingRecordWith(breedingrecord.ID(record.ID))).
		First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return api.BreedingDetail{}, fmt.Errorf("load birth: %w", err)
	}
	if err == nil {
		item, err := s.birthSummary(ctx, client, birth)
		if err != nil {
			return api.BreedingDetail{}, err
		}
		detail.Birth = &item
	}
	return detail, nil
}

// Create registers a mating and calculates the due date on the server.
func (s *Service) Create(ctx context.Context, actorID string, in CreateInput) (api.BreedingDetail, []string, error) {
	sheepID, err := uuid.Parse(in.SheepID)
	if err != nil {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"sheep_id": "请选择母羊"}}
	}
	matingDate := strings.TrimSpace(in.MatingDate)
	if matingDate == "" {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"mating_date": "请选择配种日期"}}
	}
	if _, err := domain.ParseDate(matingDate); err != nil {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"mating_date": "日期格式必须为 YYYY-MM-DD"}}
	}
	if matingDate > s.settings.Today() {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"mating_date": "配种日期不能晚于今天"}}
	}
	gestation := s.settings.Current().Settings.DefaultGestationDays
	if in.GestationDays != nil {
		gestation = *in.GestationDays
	}
	if gestation < 1 || gestation > 365 {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"gestation_days": "妊娠天数必须在 1 到 365 之间"}}
	}
	dueDate, err := domain.DueDate(matingDate, gestation)
	if err != nil {
		return api.BreedingDetail{}, nil, &ValidationError{Fields: map[string]string{"gestation_days": "无法计算预产期"}}
	}

	var detail api.BreedingDetail
	warnings := []string{}
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		owner, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if owner.Sex != sheep.SexFemale {
			return &ValidationError{Fields: map[string]string{"sheep_id": "只有母羊可以创建配种记录"}}
		}
		if owner.Status != sheep.StatusActive {
			return &ValidationError{Fields: map[string]string{"sheep_id": "只有正常在养的母羊可以创建配种记录"}}
		}
		if owner.BirthDate != "" && matingDate < owner.BirthDate {
			return &ValidationError{Fields: map[string]string{"mating_date": "配种日期不能早于母羊出生日期"}}
		}
		existing, err := tx.BreedingRecord.Query().
			Where(
				breedingrecord.HasSheepWith(sheep.ID(sheepID)),
				breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			).
			All(ctx)
		if err != nil {
			return fmt.Errorf("check active records: %w", err)
		}
		if len(existing) > 0 {
			warnings = append(warnings, fmt.Sprintf("该羊只已有 %d 条未完成的配种记录，请确认是否重复登记。", len(existing)))
		}
		row, err := tx.BreedingRecord.Create().
			SetSheepID(sheepID).
			SetMatingDate(matingDate).
			SetGestationDays(gestation).
			SetCalculatedDueDate(dueDate).
			SetDueDate(dueDate).
			SetStatus(breedingrecord.StatusPendingConfirmation).
			SetNotes(strings.TrimSpace(in.Notes)).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create breeding record: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "breeding.create", "breeding_record", row.ID.String(), nil, map[string]any{
			"sheep_id":            sheepID.String(),
			"mating_date":         matingDate,
			"gestation_days":      gestation,
			"calculated_due_date": dueDate,
			"status":              string(breedingrecord.StatusPendingConfirmation),
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), row.ID.String())
		return err
	})
	if err != nil {
		return api.BreedingDetail{}, nil, err
	}
	return detail, warnings, nil
}

// Confirm marks a pending record as confirmed pregnant.
func (s *Service) Confirm(ctx context.Context, actorID, id string) (api.BreedingDetail, error) {
	recordID, err := uuid.Parse(id)
	if err != nil {
		return api.BreedingDetail{}, ErrNotFound
	}
	now := s.now().UTC()
	var detail api.BreedingDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		record, err := tx.BreedingRecord.Get(ctx, recordID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if record.Status == breedingrecord.StatusConfirmed {
			detail, err = s.get(ctx, tx.Client(), id)
			return err
		}
		if record.Status != breedingrecord.StatusPendingConfirmation {
			return ErrConflict
		}
		if _, err := tx.BreedingRecord.UpdateOneID(recordID).
			SetStatus(breedingrecord.StatusConfirmed).
			SetConfirmedAt(now).
			Save(ctx); err != nil {
			return fmt.Errorf("confirm breeding record: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "breeding.confirm", "breeding_record", id, map[string]any{
			"status": string(record.Status),
		}, map[string]any{
			"status":       string(breedingrecord.StatusConfirmed),
			"confirmed_at": now,
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), id)
		return err
	})
	if err != nil {
		return api.BreedingDetail{}, err
	}
	return detail, nil
}

// MarkNotPregnant ends a record without a birth.
func (s *Service) MarkNotPregnant(ctx context.Context, actorID, id string) (api.BreedingDetail, error) {
	return s.finish(ctx, actorID, id, breedingrecord.StatusNotPregnant, "breeding.not_pregnant")
}

// Cancel abandons a record.
func (s *Service) Cancel(ctx context.Context, actorID, id string) (api.BreedingDetail, error) {
	return s.finish(ctx, actorID, id, breedingrecord.StatusCancelled, "breeding.cancel")
}

func (s *Service) finish(ctx context.Context, actorID, id string, target breedingrecord.Status, action string) (api.BreedingDetail, error) {
	recordID, err := uuid.Parse(id)
	if err != nil {
		return api.BreedingDetail{}, ErrNotFound
	}
	var detail api.BreedingDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		record, err := tx.BreedingRecord.Get(ctx, recordID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if record.Status == target {
			detail, err = s.get(ctx, tx.Client(), id)
			return err
		}
		if record.Status != breedingrecord.StatusPendingConfirmation && record.Status != breedingrecord.StatusConfirmed {
			return ErrConflict
		}
		if _, err := tx.BreedingRecord.UpdateOneID(recordID).SetStatus(target).Save(ctx); err != nil {
			return fmt.Errorf("update breeding status: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, action, "breeding_record", id, map[string]any{
			"status": string(record.Status),
		}, map[string]any{"status": string(target)}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), id)
		return err
	})
	if err != nil {
		return api.BreedingDetail{}, err
	}
	return detail, nil
}

// AdjustDueDate manually moves the due date and records why.
func (s *Service) AdjustDueDate(ctx context.Context, actorID, id string, in AdjustInput) (api.BreedingDetail, error) {
	recordID, err := uuid.Parse(id)
	if err != nil {
		return api.BreedingDetail{}, ErrNotFound
	}
	dueDate := strings.TrimSpace(in.DueDate)
	if _, err := domain.ParseDate(dueDate); err != nil {
		return api.BreedingDetail{}, &ValidationError{Fields: map[string]string{"due_date": "日期格式必须为 YYYY-MM-DD"}}
	}
	var detail api.BreedingDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		record, err := tx.BreedingRecord.Get(ctx, recordID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if record.Status != breedingrecord.StatusPendingConfirmation && record.Status != breedingrecord.StatusConfirmed {
			return ErrConflict
		}
		if record.DueDate == dueDate {
			return &ValidationError{Fields: map[string]string{"due_date": "新预产期与当前预产期相同"}}
		}
		if dueDate < record.MatingDate {
			return &ValidationError{Fields: map[string]string{"due_date": "预产期不能早于配种日期"}}
		}
		if _, err := tx.BreedingRecord.UpdateOneID(recordID).
			SetDueDate(dueDate).
			SetDueDateAdjusted(true).
			Save(ctx); err != nil {
			return fmt.Errorf("adjust due date: %w", err)
		}
		if _, err := tx.DueDateHistory.Create().
			SetBreedingRecordID(recordID).
			SetOldDueDate(record.DueDate).
			SetNewDueDate(dueDate).
			SetReason(strings.TrimSpace(in.Reason)).
			SetChangedAt(s.now().UTC()).
			Save(ctx); err != nil {
			return fmt.Errorf("write due date history: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "breeding.adjust_due_date", "breeding_record", id, map[string]any{
			"due_date": record.DueDate,
		}, map[string]any{
			"due_date": dueDate,
			"reason":   strings.TrimSpace(in.Reason),
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), id)
		return err
	})
	if err != nil {
		return api.BreedingDetail{}, err
	}
	return detail, nil
}

func (s *Service) load(ctx context.Context, client *ent.Client, id string) (*ent.BreedingRecord, error) {
	recordID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrNotFound
	}
	record, err := client.BreedingRecord.Query().
		Where(breedingrecord.ID(recordID)).
		WithSheep(withCurrentPhoto).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load breeding record: %w", err)
	}
	return record, nil
}

func (s *Service) birthSummary(ctx context.Context, client *ent.Client, row *ent.BirthRecord) (api.BirthSummary, error) {
	total, err := client.BirthLamb.Query().Where(birthlamb.HasBirthRecordWith(birthrecord.ID(row.ID))).Count(ctx)
	if err != nil {
		return api.BirthSummary{}, fmt.Errorf("count lambs: %w", err)
	}
	live, err := client.BirthLamb.Query().
		Where(birthlamb.HasBirthRecordWith(birthrecord.ID(row.ID)), birthlamb.OutcomeEQ(birthlamb.OutcomeLive)).
		Count(ctx)
	if err != nil {
		return api.BirthSummary{}, fmt.Errorf("count live lambs: %w", err)
	}
	return api.BirthSummary{
		ID:               row.ID.String(),
		BreedingRecordID: row.BreedingRecordID.String(),
		SheepID:          row.SheepID.String(),
		ActualBirthDate:  row.ActualBirthDate,
		TotalLambs:       total,
		LiveLambs:        live,
		DeadLambs:        total - live,
		Notes:            row.Notes,
		CreatedAt:        row.CreatedAt.UTC(),
		UpdatedAt:        row.UpdatedAt.UTC(),
	}, nil
}

func withCurrentPhoto(q *ent.SheepQuery) {
	q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
		pq.Where(sheepphoto.IsCurrent(true))
	})
}

func toSheepRef(owner *ent.Sheep) *api.SheepRef {
	ref := &api.SheepRef{
		ID:        owner.ID.String(),
		SheepCode: owner.SheepCode,
		Name:      owner.Name,
		Sex:       string(owner.Sex),
		Status:    string(owner.Status),
	}
	for _, photo := range owner.Edges.Photos {
		if photo.IsCurrent {
			id := photo.ID.String()
			ref.PhotoID = &id
			break
		}
	}
	return ref
}

func toSummary(record *ent.BreedingRecord, today string, reminderDays int) api.BreedingSummary {
	out := api.BreedingSummary{
		ID:                record.ID.String(),
		SheepID:           record.SheepID.String(),
		MatingDate:        record.MatingDate,
		GestationDays:     record.GestationDays,
		CalculatedDueDate: record.CalculatedDueDate,
		DueDate:           record.DueDate,
		DueDateAdjusted:   record.DueDateAdjusted,
		Status:            string(record.Status),
		Notes:             record.Notes,
		CreatedAt:         record.CreatedAt.UTC(),
		UpdatedAt:         record.UpdatedAt.UTC(),
		DaysUntil:         domain.DaysUntil(today, record.DueDate),
		Bucket:            string(domain.ClassifyDue(today, record.DueDate, reminderDays)),
	}
	if !record.ConfirmedAt.IsZero() {
		t := record.ConfirmedAt.UTC()
		out.ConfirmedAt = &t
	}
	return out
}
