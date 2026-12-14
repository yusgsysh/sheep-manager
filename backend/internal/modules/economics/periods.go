package economics

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/accountingperiod"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
)

// ListPeriods returns accounting periods ordered by month.
func (s *Service) ListPeriods(ctx context.Context) ([]api.AccountingPeriod, error) {
	rows, err := s.client.AccountingPeriod.Query().
		Order(ent.Desc(accountingperiod.FieldMonth)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list accounting periods: %w", err)
	}
	out := make([]api.AccountingPeriod, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPeriod(row))
	}
	return out, nil
}

// ClosePeriod locks a YYYY-MM month against new postings or edits.
func (s *Service) ClosePeriod(ctx context.Context, actorID, month, notes string) (api.AccountingPeriod, error) {
	month = trim(month)
	if !validMonth(month) {
		return api.AccountingPeriod{}, &ValidationError{Fields: map[string]string{"month": "月份格式必须为 YYYY-MM"}}
	}
	var out api.AccountingPeriod
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		existing, err := tx.AccountingPeriod.Query().Where(accountingperiod.MonthEQ(month)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("load accounting period: %w", err)
		}
		if err == nil && existing.Status == accountingperiod.StatusClosed {
			return ErrConflict
		}
		now := s.nowUTC()
		if ent.IsNotFound(err) {
			row, err := tx.AccountingPeriod.Create().
				SetMonth(month).
				SetStatus(accountingperiod.StatusClosed).
				SetClosedAt(now).
				SetNotes(strings.TrimSpace(notes)).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create accounting period: %w", err)
			}
			out = toPeriod(row)
		} else {
			row, err := tx.AccountingPeriod.UpdateOneID(existing.ID).
				SetStatus(accountingperiod.StatusClosed).
				SetClosedAt(now).
				SetNotes(strings.TrimSpace(notes)).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("close accounting period: %w", err)
			}
			out = toPeriod(row)
		}
		if err := audit.Record(ctx, tx, actorID, "accounting_period.close", "accounting_period", month, map[string]any{"status": "open"}, map[string]any{
			"status": "closed", "notes": strings.TrimSpace(notes),
		}); err != nil {
			return err
		}
		return nil
	})
	return out, err
}

// ReopenPeriod unlocks a closed month and records an audit entry.
func (s *Service) ReopenPeriod(ctx context.Context, actorID, id string) (api.AccountingPeriod, error) {
	periodID, err := uuid.Parse(id)
	if err != nil {
		return api.AccountingPeriod{}, ErrNotFound
	}
	var out api.AccountingPeriod
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.AccountingPeriod.Get(ctx, periodID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if current.Status == accountingperiod.StatusOpen {
			return ErrConflict
		}
		row, err := tx.AccountingPeriod.UpdateOneID(periodID).
			SetStatus(accountingperiod.StatusOpen).
			ClearClosedAt().
			Save(ctx)
		if err != nil {
			return fmt.Errorf("reopen accounting period: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "accounting_period.reopen", "accounting_period", current.Month, map[string]any{
			"status": "closed",
		}, map[string]any{"status": "open"}); err != nil {
			return err
		}
		out = toPeriod(row)
		return nil
	})
	return out, err
}

func toPeriod(row *ent.AccountingPeriod) api.AccountingPeriod {
	out := api.AccountingPeriod{
		ID:        row.ID.String(),
		Month:     row.Month,
		Status:    string(row.Status),
		Notes:     row.Notes,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if !row.ClosedAt.IsZero() {
		value := row.ClosedAt.UTC()
		out.ClosedAt = &value
	}
	return out
}
