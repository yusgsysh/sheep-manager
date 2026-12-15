package economics

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/productionbatch"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
)

type BatchInput struct {
	Code      string
	Name      string
	StartDate string
	EndDate   string
	Status    string
	Notes     string
}

// ListBatches returns production batches with sheep counts.
func (s *Service) ListBatches(ctx context.Context) ([]api.ProductionBatch, error) {
	rows, err := s.client.ProductionBatch.Query().
		Order(ent.Desc(productionbatch.FieldStartDate), ent.Asc(productionbatch.FieldCode)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list batches: %w", err)
	}
	counts, err := s.batchCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.ProductionBatch, 0, len(rows))
	for _, row := range rows {
		out = append(out, toBatch(row, counts[row.ID]))
	}
	return out, nil
}

func (s *Service) batchCounts(ctx context.Context) (map[uuid.UUID]int, error) {
	var rows []struct {
		BatchID uuid.UUID `json:"batch_id"`
		Count   int       `json:"count"`
	}
	if err := s.client.Sheep.Query().
		Where(sheep.BatchIDNotNil()).
		GroupBy(sheep.FieldBatchID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("count batch sheep: %w", err)
	}
	out := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		out[row.BatchID] = row.Count
	}
	return out, nil
}

// CreateBatch registers a production batch.
func (s *Service) CreateBatch(ctx context.Context, actorID string, in BatchInput) (api.ProductionBatch, error) {
	fields := map[string]string{}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		fields["name"] = "批次名称不能为空且不超过 100 个字符"
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if code == "" {
		code = "B-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString()[:8], "-", ""))
	}
	if len(code) > 50 {
		fields["code"] = "批次编号不能超过 50 个字符"
	}
	start := strings.TrimSpace(in.StartDate)
	if !validDate(start) {
		fields["start_date"] = "开始日期格式必须为 YYYY-MM-DD"
	}
	end := strings.TrimSpace(in.EndDate)
	if end != "" {
		if !validDate(end) {
			fields["end_date"] = "结束日期格式必须为 YYYY-MM-DD"
		} else if validDate(start) && end < start {
			fields["end_date"] = "结束日期不能早于开始日期"
		}
	}
	status := productionbatch.StatusActive
	if in.Status == string(productionbatch.StatusClosed) {
		status = productionbatch.StatusClosed
	} else if in.Status != "" && in.Status != string(productionbatch.StatusActive) {
		fields["status"] = "状态必须为 active 或 closed"
	}
	if len(fields) > 0 {
		return api.ProductionBatch{}, &ValidationError{Fields: fields}
	}
	var out api.ProductionBatch
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		builder := tx.ProductionBatch.Create().
			SetCode(code).
			SetName(name).
			SetStartDate(start).
			SetStatus(status).
			SetNotes(strings.TrimSpace(in.Notes))
		if end != "" {
			builder = builder.SetEndDate(end)
		}
		row, err := builder.Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) {
				return &ValidationError{Fields: map[string]string{"code": "批次编号已存在"}}
			}
			return fmt.Errorf("create batch: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "batch.create", "production_batch", row.ID.String(), nil, map[string]any{
			"code": code, "name": name,
		}); err != nil {
			return err
		}
		out = toBatch(row, 0)
		return nil
	})
	return out, err
}

// UpdateBatch edits a production batch.
func (s *Service) UpdateBatch(ctx context.Context, actorID, id string, in BatchInput) (api.ProductionBatch, error) {
	batchID, err := uuid.Parse(id)
	if err != nil {
		return api.ProductionBatch{}, ErrNotFound
	}
	fields := map[string]string{}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		fields["name"] = "批次名称不能为空且不超过 100 个字符"
	}
	start := strings.TrimSpace(in.StartDate)
	if !validDate(start) {
		fields["start_date"] = "开始日期格式必须为 YYYY-MM-DD"
	}
	end := strings.TrimSpace(in.EndDate)
	if end != "" {
		if !validDate(end) {
			fields["end_date"] = "结束日期格式必须为 YYYY-MM-DD"
		} else if validDate(start) && end < start {
			fields["end_date"] = "结束日期不能早于开始日期"
		}
	}
	status := productionbatch.StatusActive
	if in.Status == string(productionbatch.StatusClosed) {
		status = productionbatch.StatusClosed
	} else if in.Status != "" && in.Status != string(productionbatch.StatusActive) {
		fields["status"] = "状态必须为 active 或 closed"
	}
	if len(fields) > 0 {
		return api.ProductionBatch{}, &ValidationError{Fields: fields}
	}
	var out api.ProductionBatch
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.ProductionBatch.Get(ctx, batchID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		builder := tx.ProductionBatch.UpdateOneID(batchID).
			SetName(name).
			SetStartDate(start).
			SetStatus(status).
			SetNotes(strings.TrimSpace(in.Notes))
		if end != "" {
			builder = builder.SetEndDate(end)
		} else {
			builder = builder.ClearEndDate()
		}
		updated, err := builder.Save(ctx)
		if err != nil {
			return fmt.Errorf("update batch: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "batch.update", "production_batch", id, map[string]any{
			"name": current.Name, "status": string(current.Status),
		}, map[string]any{
			"name": updated.Name, "status": string(updated.Status),
		}); err != nil {
			return err
		}
		count, err := tx.Sheep.Query().Where(sheep.BatchIDEQ(batchID)).Count(ctx)
		if err != nil {
			return err
		}
		out = toBatch(updated, count)
		return nil
	})
	return out, err
}

func toBatch(row *ent.ProductionBatch, count int) api.ProductionBatch {
	out := api.ProductionBatch{
		ID:         row.ID.String(),
		Code:       row.Code,
		Name:       row.Name,
		StartDate:  row.StartDate,
		Status:     string(row.Status),
		Notes:      row.Notes,
		SheepCount: count,
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
	}
	if row.EndDate != "" {
		end := row.EndDate
		out.EndDate = &end
	}
	return out
}
