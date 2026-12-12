package sheep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepstatushistory"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	"github.com/yusgsysh/sheep-manager/backend/internal/sheepcode"
)

// ErrNotFound is returned when a sheep does not exist.
var ErrNotFound = errors.New("sheep not found")

// ErrConflict is returned for invalid lifecycle transitions.
var ErrConflict = errors.New("operation conflicts with the current state")

// ActiveBreedingError lists unfinished breeding records that block a status
// change unless the caller explicitly forces it.
type ActiveBreedingError struct {
	Records []api.BreedingSummary
}

func (e *ActiveBreedingError) Error() string {
	return "sheep still has unfinished breeding records"
}

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

// ListParams filters the sheep list.
type ListParams struct {
	Status string
	Sex    string
	Query  string
	Sort   string
	Limit  int
	Offset int
}

// CreateInput is the sheep creation payload.
type CreateInput struct {
	Name      string
	Sex       string
	BirthDate *string
	Notes     string
}

// UpdateInput uses three-state fields: absent (do not change), null (clear) or
// a value. This lets the client clear the optional birth date.
type UpdateInput struct {
	Name      nullableString `json:"name"`
	Sex       *string        `json:"sex"`
	BirthDate nullableString `json:"birth_date"`
	Notes     nullableString `json:"notes"`
}

type nullableString struct {
	Set   bool
	Value *string
}

// UnmarshalJSON implements the three-state optional string.
func (n *nullableString) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

// StatusInput changes the lifecycle status.
type StatusInput struct {
	Status      string
	ChangedDate string
	Notes       string
	Force       bool
}

// Service implements sheep profile, photo and lifecycle operations.
type Service struct {
	client   *ent.Client
	settings *settings.Service
	photos   *PhotoService
}

// NewService builds the sheep service.
func NewService(client *ent.Client, settingsService *settings.Service, photos *PhotoService) *Service {
	return &Service{client: client, settings: settingsService, photos: photos}
}

// List returns a filtered page of sheep.
func (s *Service) List(ctx context.Context, params ListParams) ([]api.Sheep, int, error) {
	today := s.settings.Today()
	snap := s.settings.Current()
	query := s.client.Sheep.Query()
	if params.Status != "" {
		query = query.Where(sheep.StatusEQ(sheep.Status(params.Status)))
	}
	if params.Sex != "" {
		query = query.Where(sheep.SexEQ(sheep.Sex(params.Sex)))
	}
	if q := strings.TrimSpace(params.Query); q != "" {
		query = query.Where(sheep.Or(
			sheep.SheepCodeContainsFold(q),
			sheep.NameContainsFold(q),
		))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count sheep: %w", err)
	}

	order := ent.Desc(sheep.FieldCreatedAt)
	switch params.Sort {
	case "code_asc":
		order = ent.Asc(sheep.FieldSheepCode)
	case "birth_asc":
		order = ent.Asc(sheep.FieldBirthDate)
	}
	rows, err := query.
		WithPhotos(func(q *ent.SheepPhotoQuery) {
			q.Where(sheepphoto.IsCurrent(true))
		}).
		Order(order).
		Limit(params.Limit).
		Offset(params.Offset).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list sheep: %w", err)
	}

	active, err := s.activeBreeding(ctx, rows, today, snap.Settings.ReminderDaysBefore)
	if err != nil {
		return nil, 0, err
	}
	out := make([]api.Sheep, 0, len(rows))
	for _, row := range rows {
		item := toSheep(row)
		if record, ok := active[row.ID]; ok {
			item.ActiveBreeding = record
		}
		out = append(out, item)
	}
	return out, total, nil
}

// Get returns the full profile with all related history.
func (s *Service) Get(ctx context.Context, id string) (api.SheepDetail, error) {
	return s.get(ctx, s.client, id)
}

// get also accepts a transaction-bound client so mutations can build their
// complete response before committing. A post-commit read could fail after the
// write succeeded, causing an idempotent retry to repeat that write.
func (s *Service) get(ctx context.Context, client *ent.Client, id string) (api.SheepDetail, error) {
	sheepID, err := uuid.Parse(id)
	if err != nil {
		return api.SheepDetail{}, ErrNotFound
	}
	snap := s.settings.Current()
	today := s.settings.Today()

	row, err := client.Sheep.Query().
		Where(sheep.ID(sheepID)).
		WithPhotos(func(q *ent.SheepPhotoQuery) {
			q.Order(ent.Desc(sheepphoto.FieldUploadedAt))
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return api.SheepDetail{}, ErrNotFound
		}
		return api.SheepDetail{}, fmt.Errorf("load sheep: %w", err)
	}

	breeding, err := client.BreedingRecord.Query().
		Where(breedingrecord.HasSheepWith(sheep.ID(sheepID))).
		Order(ent.Desc(breedingrecord.FieldMatingDate)).
		All(ctx)
	if err != nil {
		return api.SheepDetail{}, fmt.Errorf("load breeding history: %w", err)
	}
	births, err := client.BirthRecord.Query().
		Where(birthrecord.HasSheepWith(sheep.ID(sheepID))).
		Order(ent.Desc(birthrecord.FieldActualBirthDate)).
		All(ctx)
	if err != nil {
		return api.SheepDetail{}, fmt.Errorf("load birth history: %w", err)
	}
	counts, err := birthCounts(ctx, client, births)
	if err != nil {
		return api.SheepDetail{}, err
	}
	history, err := client.SheepStatusHistory.Query().
		Where(sheepstatushistory.HasSheepWith(sheep.ID(sheepID))).
		Order(ent.Desc(sheepstatushistory.FieldChangedAt)).
		All(ctx)
	if err != nil {
		return api.SheepDetail{}, fmt.Errorf("load status history: %w", err)
	}

	detail := api.SheepDetail{
		Sheep:           toSheep(row),
		Photos:          make([]api.Photo, 0, len(row.Edges.Photos)),
		BreedingRecords: make([]api.BreedingSummary, 0, len(breeding)),
		BirthRecords:    make([]api.BirthSummary, 0, len(births)),
		StatusHistory:   make([]api.StatusChange, 0, len(history)),
	}
	for _, photo := range row.Edges.Photos {
		detail.Photos = append(detail.Photos, toPhoto(photo))
	}
	for _, record := range breeding {
		item := toBreeding(record, today, snap.Settings.ReminderDaysBefore)
		if item.Status == string(breedingrecord.StatusPendingConfirmation) || item.Status == string(breedingrecord.StatusConfirmed) {
			if detail.ActiveBreeding == nil || item.DueDate < detail.ActiveBreeding.DueDate {
				detail.ActiveBreeding = &item
			}
		}
		detail.BreedingRecords = append(detail.BreedingRecords, item)
	}
	for _, record := range births {
		detail.BirthRecords = append(detail.BirthRecords, toBirth(record, counts[record.ID]))
	}
	for _, change := range history {
		detail.StatusHistory = append(detail.StatusHistory, api.StatusChange{
			PreviousStatus: string(change.PreviousStatus),
			NewStatus:      string(change.NewStatus),
			ChangedAt:      change.ChangedAt.UTC(),
			Notes:          change.Notes,
		})
	}
	return detail, nil
}

// Create registers a new sheep and allocates its permanent code.
func (s *Service) Create(ctx context.Context, actorID string, in CreateInput) (api.SheepDetail, error) {
	if err := s.validateCreate(in); err != nil {
		return api.SheepDetail{}, err
	}
	var detail api.SheepDetail
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		code, err := sheepcode.Next(ctx, tx)
		if err != nil {
			return err
		}
		builder := tx.Sheep.Create().
			SetSheepCode(code).
			SetSex(sheep.Sex(in.Sex)).
			SetNotes(strings.TrimSpace(in.Notes))
		if name := strings.TrimSpace(in.Name); name != "" {
			builder = builder.SetName(name)
		}
		if in.BirthDate != nil && *in.BirthDate != "" {
			builder = builder.SetBirthDate(*in.BirthDate)
		}
		row, err := builder.Save(ctx)
		if err != nil {
			return fmt.Errorf("create sheep: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "sheep.create", "sheep", row.ID.String(), nil, map[string]any{
			"sheep_code": row.SheepCode,
			"sex":        string(row.Sex),
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), row.ID.String())
		return err
	})
	if err != nil {
		return api.SheepDetail{}, err
	}
	return detail, nil
}

// Update edits the mutable profile fields.
func (s *Service) Update(ctx context.Context, actorID, id string, in UpdateInput) (api.SheepDetail, error) {
	sheepID, err := uuid.Parse(id)
	if err != nil {
		return api.SheepDetail{}, ErrNotFound
	}
	if in.Sex != nil && !validSex(*in.Sex) {
		return api.SheepDetail{}, &ValidationError{Fields: map[string]string{"sex": "性别必须是 male、female 或 unknown"}}
	}
	if in.Name.Set && in.Name.Value != nil && utf8.RuneCountInString(strings.TrimSpace(*in.Name.Value)) > 100 {
		return api.SheepDetail{}, &ValidationError{Fields: map[string]string{"name": "名称不能超过 100 个字符"}}
	}
	if in.BirthDate.Set && in.BirthDate.Value != nil {
		if err := s.validateDate(*in.BirthDate.Value); err != nil {
			return api.SheepDetail{}, err
		}
	}
	var oldValues map[string]any
	var detail api.SheepDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		oldValues = map[string]any{
			"name":       current.Name,
			"sex":        string(current.Sex),
			"birth_date": current.BirthDate,
			"notes":      current.Notes,
		}
		builder := tx.Sheep.UpdateOneID(sheepID)
		if in.Name.Set {
			if in.Name.Value == nil || strings.TrimSpace(*in.Name.Value) == "" {
				builder = builder.ClearName()
			} else {
				builder = builder.SetName(strings.TrimSpace(*in.Name.Value))
			}
		}
		if in.Sex != nil {
			builder = builder.SetSex(sheep.Sex(*in.Sex))
		}
		if in.BirthDate.Set {
			if in.BirthDate.Value == nil || *in.BirthDate.Value == "" {
				builder = builder.ClearBirthDate()
			} else {
				builder = builder.SetBirthDate(*in.BirthDate.Value)
			}
		}
		if in.Notes.Set {
			if in.Notes.Value == nil {
				builder = builder.ClearNotes()
			} else {
				builder = builder.SetNotes(strings.TrimSpace(*in.Notes.Value))
			}
		}
		updated, err := builder.Save(ctx)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, actorID, "sheep.update", "sheep", id, oldValues, map[string]any{
			"name":       updated.Name,
			"sex":        string(updated.Sex),
			"birth_date": updated.BirthDate,
			"notes":      updated.Notes,
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), id)
		return err
	})
	if err != nil {
		return api.SheepDetail{}, err
	}
	return detail, nil
}

// ChangeStatus moves an active sheep to sold/deceased/culled.
func (s *Service) ChangeStatus(ctx context.Context, actorID, id string, in StatusInput) (api.SheepDetail, error) {
	sheepID, err := uuid.Parse(id)
	if err != nil {
		return api.SheepDetail{}, ErrNotFound
	}
	target := sheep.Status(in.Status)
	if target != sheep.StatusSold && target != sheep.StatusDeceased && target != sheep.StatusCulled {
		return api.SheepDetail{}, &ValidationError{Fields: map[string]string{"status": "目标状态必须是 sold、deceased 或 culled"}}
	}
	changedDate := strings.TrimSpace(in.ChangedDate)
	if changedDate == "" {
		changedDate = s.settings.Today()
	}
	if _, err := domain.ParseDate(changedDate); err != nil {
		return api.SheepDetail{}, &ValidationError{Fields: map[string]string{"changed_date": "日期格式必须为 YYYY-MM-DD"}}
	}
	changedAt, _ := domain.ParseDate(changedDate)

	var blocking []api.BreedingSummary
	var detail api.SheepDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if current.Status != sheep.StatusActive {
			return ErrConflict
		}
		active, err := tx.BreedingRecord.Query().
			Where(
				breedingrecord.HasSheepWith(sheep.ID(sheepID)),
				breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
			).
			Order(ent.Asc(breedingrecord.FieldDueDate)).
			All(ctx)
		if err != nil {
			return fmt.Errorf("check active breeding records: %w", err)
		}
		cancelledIDs := make([]string, 0, len(active))
		if len(active) > 0 {
			if !in.Force {
				today := s.settings.Today()
				for _, record := range active {
					blocking = append(blocking, toBreeding(record, today, s.settings.Current().Settings.ReminderDaysBefore))
				}
				return &ActiveBreedingError{Records: blocking}
			}
			for _, record := range active {
				if _, err := tx.BreedingRecord.UpdateOneID(record.ID).
					SetStatus(breedingrecord.StatusCancelled).
					Save(ctx); err != nil {
					return fmt.Errorf("cancel active breeding record: %w", err)
				}
				cancelledIDs = append(cancelledIDs, record.ID.String())
				if err := audit.Record(ctx, tx, actorID, "breeding.cancel", "breeding_record", record.ID.String(), map[string]any{
					"status": string(record.Status),
				}, map[string]any{
					"status":       string(breedingrecord.StatusCancelled),
					"reason":       "forced_sheep_status_change",
					"sheep_id":     sheepID.String(),
					"sheep_status": string(target),
					"changed_date": changedDate,
				}); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Sheep.UpdateOneID(sheepID).SetStatus(target).Save(ctx); err != nil {
			return err
		}
		if _, err := tx.SheepStatusHistory.Create().
			SetSheepID(sheepID).
			SetPreviousStatus(sheepstatushistory.PreviousStatus(current.Status)).
			SetNewStatus(sheepstatushistory.NewStatus(target)).
			SetChangedAt(changedAt).
			SetNotes(strings.TrimSpace(in.Notes)).
			Save(ctx); err != nil {
			return fmt.Errorf("write status history: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "sheep.status_change", "sheep", id, map[string]any{
			"status": string(current.Status),
		}, map[string]any{
			"status":                        string(target),
			"changed_date":                  changedDate,
			"notes":                         strings.TrimSpace(in.Notes),
			"cancelled_breeding_record_ids": cancelledIDs,
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), id)
		return err
	})
	if err != nil {
		return api.SheepDetail{}, err
	}
	return detail, nil
}

func (s *Service) validateCreate(in CreateInput) error {
	fields := map[string]string{}
	if utf8.RuneCountInString(strings.TrimSpace(in.Name)) > 100 {
		fields["name"] = "名称不能超过 100 个字符"
	}
	if !validSex(in.Sex) {
		fields["sex"] = "性别必须是 male、female 或 unknown"
	}
	if in.BirthDate != nil && *in.BirthDate != "" {
		if _, err := domain.ParseDate(*in.BirthDate); err != nil {
			fields["birth_date"] = "日期格式必须为 YYYY-MM-DD"
		} else if s.settings.Today() < *in.BirthDate {
			fields["birth_date"] = "出生日期不能晚于今天"
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func validSex(value string) bool {
	switch value {
	case "male", "female", "unknown":
		return true
	}
	return false
}

func (s *Service) validateDate(value string) error {
	if _, err := domain.ParseDate(value); err != nil {
		return &ValidationError{Fields: map[string]string{"birth_date": "日期格式必须为 YYYY-MM-DD"}}
	}
	if s.settings.Today() < value {
		return &ValidationError{Fields: map[string]string{"birth_date": "出生日期不能晚于今天"}}
	}
	return nil
}

func (s *Service) activeBreeding(ctx context.Context, rows []*ent.Sheep, today string, reminderDays int) (map[uuid.UUID]*api.BreedingSummary, error) {
	out := map[uuid.UUID]*api.BreedingSummary{}
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	records, err := s.client.BreedingRecord.Query().
		Where(
			breedingrecord.HasSheepWith(sheep.IDIn(ids...)),
			breedingrecord.StatusIn(breedingrecord.StatusPendingConfirmation, breedingrecord.StatusConfirmed),
		).
		Order(ent.Asc(breedingrecord.FieldDueDate)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load active breeding records: %w", err)
	}
	for _, record := range records {
		if _, exists := out[record.SheepID]; exists {
			continue
		}
		item := toBreeding(record, today, reminderDays)
		item.Sheep = nil
		out[record.SheepID] = &item
	}
	return out, nil
}

func toSheep(row *ent.Sheep) api.Sheep {
	out := api.Sheep{
		ID:        row.ID.String(),
		SheepCode: row.SheepCode,
		Name:      row.Name,
		Sex:       string(row.Sex),
		Status:    string(row.Status),
		Notes:     row.Notes,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.BirthDate != "" {
		birthDate := row.BirthDate
		out.BirthDate = &birthDate
	}
	if photo := currentPhoto(row.Edges.Photos); photo != nil {
		id := photo.ID.String()
		out.PhotoID = &id
	}
	return out
}

func currentPhoto(photos []*ent.SheepPhoto) *ent.SheepPhoto {
	for _, photo := range photos {
		if photo.IsCurrent {
			return photo
		}
	}
	return nil
}

func toBreeding(record *ent.BreedingRecord, today string, reminderDays int) api.BreedingSummary {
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
	if record.Edges.Sheep != nil {
		out.Sheep = toSheepRef(record.Edges.Sheep, nil)
	}
	return out
}

func toSheepRef(row *ent.Sheep, photoID *string) *api.SheepRef {
	return &api.SheepRef{
		ID:        row.ID.String(),
		SheepCode: row.SheepCode,
		Name:      row.Name,
		Sex:       string(row.Sex),
		Status:    string(row.Status),
		PhotoID:   photoID,
	}
}

func toPhoto(row *ent.SheepPhoto) api.Photo {
	return api.Photo{
		ID:              row.ID.String(),
		SheepID:         row.SheepID.String(),
		URL:             "/api/v1/photos/" + row.ID.String(),
		ThumbnailURL:    "/api/v1/photos/" + row.ID.String() + "/thumbnail",
		OriginalName:    row.OriginalName,
		MimeType:        row.MimeType,
		FileSize:        row.FileSize,
		ThumbnailWidth:  row.ThumbnailWidth,
		ThumbnailHeight: row.ThumbnailHeight,
		IsCurrent:       row.IsCurrent,
		Notes:           row.Notes,
		UploadedAt:      row.UploadedAt.UTC(),
	}
}

type birthCount struct {
	total int
	live  int
}

// birthCounts loads all lamb outcomes for the page in one query instead of
// issuing two aggregate queries per birth record.
func birthCounts(ctx context.Context, client *ent.Client, births []*ent.BirthRecord) (map[uuid.UUID]birthCount, error) {
	counts := make(map[uuid.UUID]birthCount, len(births))
	if len(births) == 0 {
		return counts, nil
	}
	ids := make([]uuid.UUID, 0, len(births))
	for _, row := range births {
		ids = append(ids, row.ID)
	}
	lambs, err := client.BirthLamb.Query().
		Where(birthlamb.BirthRecordIDIn(ids...)).
		Select(birthlamb.FieldBirthRecordID, birthlamb.FieldOutcome).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load birth lamb counts: %w", err)
	}
	for _, lamb := range lambs {
		count := counts[lamb.BirthRecordID]
		count.total++
		if lamb.Outcome == birthlamb.OutcomeLive {
			count.live++
		}
		counts[lamb.BirthRecordID] = count
	}
	return counts, nil
}

func toBirth(row *ent.BirthRecord, count birthCount) api.BirthSummary {
	return api.BirthSummary{
		ID:               row.ID.String(),
		BreedingRecordID: row.BreedingRecordID.String(),
		SheepID:          row.SheepID.String(),
		ActualBirthDate:  row.ActualBirthDate,
		TotalLambs:       count.total,
		LiveLambs:        count.live,
		DeadLambs:        count.total - count.live,
		Notes:            row.Notes,
		CreatedAt:        row.CreatedAt.UTC(),
		UpdatedAt:        row.UpdatedAt.UTC(),
	}
}
