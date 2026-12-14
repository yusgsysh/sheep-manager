// Package valuation maintains the append-only livestock biological asset
// ledger. Services call it inside their own database transaction so cost
// recognition, write-offs and business status changes commit atomically.
package valuation

import (
	"context"
	"fmt"
	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/livestockvaluation"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
)

// Append adds one valuation ledger entry.
func Append(ctx context.Context, tx *ent.Tx, sheepID uuid.UUID, date string, entryType livestockvaluation.EntryType, amountCents int64, estimate *int64, basis, sourceType, sourceID string, transactionID *uuid.UUID) error {
	builder := tx.LivestockValuation.Create().
		SetSheepID(sheepID).
		SetValuationDate(date).
		SetEntryType(entryType).
		SetAmountCents(amountCents)
	if basis != "" {
		builder = builder.SetBasis(basis)
	}
	if sourceType != "" {
		builder = builder.SetSourceType(sourceType)
	}
	if sourceID != "" {
		builder = builder.SetSourceID(sourceID)
	}
	if transactionID != nil && *transactionID != uuid.Nil {
		builder = builder.SetTransactionID(*transactionID)
	}
	if estimate != nil {
		builder = builder.SetEstimatedSaleValueCents(*estimate)
	}
	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf("append livestock valuation: %w", err)
	}
	return nil
}

// BookValue returns the current accumulated book value of one sheep.
func BookValue(ctx context.Context, client *ent.Client, sheepID uuid.UUID) (int64, error) {
	rows, err := client.LivestockValuation.Query().
		Where(livestockvaluation.SheepIDEQ(sheepID)).
		Select(livestockvaluation.FieldAmountCents).
		All(ctx)
	if err != nil {
		return 0, fmt.Errorf("sum sheep book value: %w", err)
	}
	var total int64
	for _, row := range rows {
		total += row.AmountCents
	}
	return total, nil
}

// LatestEstimate returns the most recent non-zero estimated sale value for a
// sheep, or nil when no estimate has been recorded.
func LatestEstimate(ctx context.Context, client *ent.Client, sheepID uuid.UUID) (*int64, error) {
	row, err := client.LivestockValuation.Query().
		Where(
			livestockvaluation.SheepID(sheepID),
			livestockvaluation.EstimatedSaleValueCentsNotNil(),
		).
		Order(ent.Desc(livestockvaluation.FieldValuationDate), ent.Desc(livestockvaluation.FieldCreatedAt)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("load latest sheep estimate: %w", err)
	}
	value := row.EstimatedSaleValueCents
	return &value, nil
}

// WriteOff zeroes the current book value by appending a negative entry. It is
// idempotent for a sheep already carrying zero value.
func WriteOff(ctx context.Context, tx *ent.Tx, sheepID uuid.UUID, date, reason string) error {
	current, err := BookValue(ctx, tx.Client(), sheepID)
	if err != nil {
		return err
	}
	if current == 0 {
		return nil
	}
	return Append(ctx, tx, sheepID, date, livestockvaluation.EntryTypeWriteOff, -current, nil, reason, "sheep_status", sheepID.String(), nil)
}

// FormatCNY formats cents for audit text without floating point.
func FormatCNY(cents int64) string {
	return domain.FormatCents(cents)
}
