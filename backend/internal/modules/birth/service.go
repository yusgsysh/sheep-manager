package birth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	"github.com/yusgsysh/sheep-manager/backend/internal/sheepcode"
)

// ErrNotFound is returned when a birth or breeding record does not exist.
var ErrNotFound = errors.New("birth record not found")

// ErrConflict is returned for invalid or duplicate production registration.
var ErrConflict = errors.New("birth cannot be registered for this breeding record")

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

// LambInput is one lamb in the litter.
type LambInput struct {
	Sex           string
	Outcome       string
	CreateProfile bool
	Name          string
	Notes         string
}

// CreateInput registers a production result.
type CreateInput struct {
	BreedingRecordID string
	ActualBirthDate  string
	Notes            string
	Lambs            []LambInput
}

// ProfileInput creates a missing lamb profile later.
type ProfileInput struct {
	Name  string
	Notes string
}

// ListParams filters birth records.
type ListParams struct {
	SheepID string
	From    string
	To      string
	Limit   int
	Offset  int
}

// Service implements production registration.
type Service struct {
	client   *ent.Client
	settings *settings.Service
}

// NewService builds the birth service.
func NewService(client *ent.Client, settingsService *settings.Service) *Service {
	return &Service{client: client, settings: settingsService}
}

// List returns a filtered page of production records.
func (s *Service) List(ctx context.Context, params ListParams) ([]api.BirthSummary, int, error) {
	query := s.client.BirthRecord.Query()
	if params.SheepID != "" {
		id, err := uuid.Parse(params.SheepID)
		if err != nil {
			return nil, 0, &ValidationError{Fields: map[string]string{"sheep_id": "无效的羊只编号"}}
		}
		query = query.Where(birthrecord.HasSheepWith(sheep.ID(id)))
	}
	if params.From != "" {
		if _, err := domain.ParseDate(params.From); err != nil {
			return nil, 0, &ValidationError{Fields: map[string]string{"from": "日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(birthrecord.ActualBirthDateGTE(params.From))
	}
	if params.To != "" {
		if _, err := domain.ParseDate(params.To); err != nil {
			return nil, 0, &ValidationError{Fields: map[string]string{"to": "日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(birthrecord.ActualBirthDateLTE(params.To))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count births: %w", err)
	}
	rows, err := query.
		WithSheep(func(q *ent.SheepQuery) {
			q.WithPhotos(func(pq *ent.SheepPhotoQuery) {
				pq.Where(sheepphoto.IsCurrent(true))
			})
		}).
		Order(ent.Desc(birthrecord.FieldActualBirthDate), ent.Desc(birthrecord.FieldCreatedAt)).
		Limit(params.Limit).
		Offset(params.Offset).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list births: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counts := map[uuid.UUID]litterCount{}
	if len(ids) > 0 {
		lambs, err := s.client.BirthLamb.Query().
			Where(birthlamb.HasBirthRecordWith(birthrecord.IDIn(ids...))).
			All(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("load lamb counts: %w", err)
		}
		for _, lamb := range lambs {
			item := counts[lamb.BirthRecordID]
			item.total++
			if lamb.Outcome == birthlamb.OutcomeLive {
				item.live++
			}
			counts[lamb.BirthRecordID] = item
		}
	}

	out := make([]api.BirthSummary, 0, len(rows))
	for _, row := range rows {
		item := toSummary(row, counts[row.ID])
		if owner, err := row.Edges.SheepOrErr(); err == nil {
			var photoID *string
			for _, photo := range owner.Edges.Photos {
				if photo.IsCurrent {
					id := photo.ID.String()
					photoID = &id
				}
			}
			item.Sheep = &api.SheepRef{
				ID:        owner.ID.String(),
				SheepCode: owner.SheepCode,
				Name:      owner.Name,
				Sex:       string(owner.Sex),
				Status:    string(owner.Status),
				PhotoID:   photoID,
			}
		}
		out = append(out, item)
	}
	return out, total, nil
}

// Get returns one production record with all lambs.
func (s *Service) Get(ctx context.Context, id string) (api.BirthDetail, error) {
	return s.get(ctx, s.client, id)
}

// get builds the complete response through client so write operations can use
// the transaction-bound client before their transaction commits.
func (s *Service) get(ctx context.Context, client *ent.Client, id string) (api.BirthDetail, error) {
	birthID, err := uuid.Parse(id)
	if err != nil {
		return api.BirthDetail{}, ErrNotFound
	}
	row, err := client.BirthRecord.Query().
		Where(birthrecord.ID(birthID)).
		WithSheep().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return api.BirthDetail{}, ErrNotFound
		}
		return api.BirthDetail{}, fmt.Errorf("load birth: %w", err)
	}
	lambs, err := client.BirthLamb.Query().
		Where(birthlamb.HasBirthRecordWith(birthrecord.ID(birthID))).
		WithLambSheep().
		Order(ent.Asc(birthlamb.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return api.BirthDetail{}, fmt.Errorf("load lambs: %w", err)
	}
	litter := litterCount{total: len(lambs)}
	for _, lamb := range lambs {
		if lamb.Outcome == birthlamb.OutcomeLive {
			litter.live++
		}
	}
	detail := api.BirthDetail{
		BirthSummary: toSummary(row, litter),
		Lambs:        make([]api.BirthLamb, 0, len(lambs)),
	}
	if owner, err := row.Edges.SheepOrErr(); err == nil {
		detail.Sheep = &api.SheepRef{
			ID:        owner.ID.String(),
			SheepCode: owner.SheepCode,
			Name:      owner.Name,
			Sex:       string(owner.Sex),
			Status:    string(owner.Status),
		}
	}
	for _, lamb := range lambs {
		item := api.BirthLamb{
			ID:        lamb.ID.String(),
			Sex:       string(lamb.Sex),
			Outcome:   string(lamb.Outcome),
			Notes:     lamb.Notes,
			CreatedAt: lamb.CreatedAt.UTC(),
		}
		if lambRow, err := lamb.Edges.LambSheepOrErr(); err == nil {
			item.LambSheep = &api.SheepRef{
				ID:        lambRow.ID.String(),
				SheepCode: lambRow.SheepCode,
				Name:      lambRow.Name,
				Sex:       string(lambRow.Sex),
				Status:    string(lambRow.Status),
			}
		}
		detail.Lambs = append(detail.Lambs, item)
	}
	return detail, nil
}

// Create registers a production result atomically: birth record, litter
// details, optional lamb profiles, breeding status and audit log.
func (s *Service) Create(ctx context.Context, actorID string, in CreateInput) (api.BirthDetail, error) {
	breedingID, err := uuid.Parse(in.BreedingRecordID)
	if err != nil {
		return api.BirthDetail{}, &ValidationError{Fields: map[string]string{"breeding_record_id": "请选择本次生产对应的配种记录"}}
	}
	birthDate := strings.TrimSpace(in.ActualBirthDate)
	if _, err := domain.ParseDate(birthDate); err != nil {
		return api.BirthDetail{}, &ValidationError{Fields: map[string]string{"actual_birth_date": "日期格式必须为 YYYY-MM-DD"}}
	}
	if birthDate > s.settings.Today() {
		return api.BirthDetail{}, &ValidationError{Fields: map[string]string{"actual_birth_date": "实际生产日期不能晚于今天"}}
	}
	if len(in.Lambs) == 0 {
		return api.BirthDetail{}, &ValidationError{Fields: map[string]string{"lambs": "至少需要登记一只羔羊"}}
	}
	for i, lamb := range in.Lambs {
		key := fmt.Sprintf("lambs.%d", i)
		if lamb.Sex != "male" && lamb.Sex != "female" && lamb.Sex != "unknown" {
			return api.BirthDetail{}, &ValidationError{Fields: map[string]string{key + ".sex": "羔羊性别无效"}}
		}
		if lamb.Outcome != "live" && lamb.Outcome != "stillborn" {
			return api.BirthDetail{}, &ValidationError{Fields: map[string]string{key + ".outcome": "出生结果必须是 live 或 stillborn"}}
		}
		if lamb.CreateProfile && lamb.Outcome != "live" {
			return api.BirthDetail{}, &ValidationError{Fields: map[string]string{key + ".create_profile": "死胎不创建羊只档案"}}
		}
	}

	var detail api.BirthDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		record, err := tx.BreedingRecord.Query().
			Where(breedingrecord.ID(breedingID)).
			WithSheep().
			Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if record.Status != breedingrecord.StatusPendingConfirmation && record.Status != breedingrecord.StatusConfirmed {
			return ErrConflict
		}
		if birthDate < record.MatingDate {
			return &ValidationError{Fields: map[string]string{"actual_birth_date": "实际生产日期不能早于配种日期"}}
		}
		exists, err := tx.BirthRecord.Query().
			Where(birthrecord.HasBreedingRecordWith(breedingrecord.ID(breedingID))).
			Exist(ctx)
		if err != nil {
			return fmt.Errorf("check existing birth: %w", err)
		}
		if exists {
			return ErrConflict
		}
		owner, err := record.Edges.SheepOrErr()
		if err != nil {
			return fmt.Errorf("load mother: %w", err)
		}

		birthRow, err := tx.BirthRecord.Create().
			SetBreedingRecordID(breedingID).
			SetSheepID(owner.ID).
			SetActualBirthDate(birthDate).
			SetNotes(strings.TrimSpace(in.Notes)).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create birth record: %w", err)
		}

		for _, lamb := range in.Lambs {
			builder := tx.BirthLamb.Create().
				SetBirthRecordID(birthRow.ID).
				SetSex(birthlamb.Sex(lamb.Sex)).
				SetOutcome(birthlamb.Outcome(lamb.Outcome)).
				SetNotes(strings.TrimSpace(lamb.Notes))
			if lamb.Outcome == "live" && lamb.CreateProfile {
				code, err := sheepcode.Next(ctx, tx)
				if err != nil {
					return err
				}
				profile, err := tx.Sheep.Create().
					SetSheepCode(code).
					SetSex(sheep.Sex(lamb.Sex)).
					SetBirthDate(birthDate).
					SetName(strings.TrimSpace(lamb.Name)).
					SetNotes(strings.TrimSpace(lamb.Notes)).
					Save(ctx)
				if err != nil {
					return fmt.Errorf("create lamb profile: %w", err)
				}
				builder = builder.SetLambSheepID(profile.ID)
			}
			if _, err := builder.Save(ctx); err != nil {
				return fmt.Errorf("create lamb detail: %w", err)
			}
		}

		if _, err := tx.BreedingRecord.UpdateOneID(breedingID).
			SetStatus(breedingrecord.StatusBirthed).
			Save(ctx); err != nil {
			return fmt.Errorf("complete breeding record: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "birth.create", "birth_record", birthRow.ID.String(), map[string]any{
			"breeding_record_id": breedingID.String(),
			"status":             string(record.Status),
		}, map[string]any{
			"actual_birth_date": birthDate,
			"total_lambs":       len(in.Lambs),
			"status":            string(breedingrecord.StatusBirthed),
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), birthRow.ID.String())
		return err
	})
	if err != nil {
		return api.BirthDetail{}, err
	}
	return detail, nil
}

// CreateProfile adds a sheep profile for a live lamb that was saved without
// one, then links it to the birth detail.
func (s *Service) CreateProfile(ctx context.Context, actorID, birthID, lambID string, in ProfileInput) (api.BirthDetail, error) {
	birthUUID, err := uuid.Parse(birthID)
	if err != nil {
		return api.BirthDetail{}, ErrNotFound
	}
	lambUUID, err := uuid.Parse(lambID)
	if err != nil {
		return api.BirthDetail{}, ErrNotFound
	}
	var detail api.BirthDetail
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		birthRow, err := tx.BirthRecord.Get(ctx, birthUUID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		lamb, err := tx.BirthLamb.Get(ctx, lambUUID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if lamb.BirthRecordID != birthUUID {
			return ErrNotFound
		}
		if lamb.Outcome != birthlamb.OutcomeLive {
			return &ValidationError{Fields: map[string]string{"lamb_id": "只有存活羔羊可以建立档案"}}
		}
		linked, err := tx.Sheep.Query().
			Where(sheep.HasBirthLambsWith(birthlamb.ID(lambUUID))).
			Exist(ctx)
		if err != nil {
			return fmt.Errorf("check lamb profile: %w", err)
		}
		if linked {
			return ErrConflict
		}
		code, err := sheepcode.Next(ctx, tx)
		if err != nil {
			return err
		}
		profile, err := tx.Sheep.Create().
			SetSheepCode(code).
			SetSex(sheep.Sex(lamb.Sex)).
			SetBirthDate(birthRow.ActualBirthDate).
			SetName(strings.TrimSpace(in.Name)).
			SetNotes(strings.TrimSpace(in.Notes)).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create lamb profile: %w", err)
		}
		if _, err := tx.BirthLamb.UpdateOneID(lambUUID).SetLambSheepID(profile.ID).Save(ctx); err != nil {
			return fmt.Errorf("link lamb profile: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "birth.lamb_profile", "birth_lamb", lambID, nil, map[string]any{
			"sheep_id": profile.ID.String(),
			"code":     code,
		}); err != nil {
			return err
		}
		detail, err = s.get(ctx, tx.Client(), birthID)
		return err
	})
	if err != nil {
		return api.BirthDetail{}, err
	}
	return detail, nil
}

type litterCount struct {
	total int
	live  int
}

func toSummary(row *ent.BirthRecord, litter litterCount) api.BirthSummary {
	return api.BirthSummary{
		ID:               row.ID.String(),
		BreedingRecordID: row.BreedingRecordID.String(),
		SheepID:          row.SheepID.String(),
		ActualBirthDate:  row.ActualBirthDate,
		TotalLambs:       litter.total,
		LiveLambs:        litter.live,
		DeadLambs:        litter.total - litter.live,
		Notes:            row.Notes,
		CreatedAt:        row.CreatedAt.UTC(),
		UpdatedAt:        row.UpdatedAt.UTC(),
	}
}
