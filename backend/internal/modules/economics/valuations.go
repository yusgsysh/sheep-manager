package economics

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/costallocation"
	"github.com/yusgsysh/sheep-manager/backend/ent/economictransaction"
	"github.com/yusgsysh/sheep-manager/backend/ent/livestockvaluation"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/valuation"
)

// ValuationInput records a manual/initial biological asset value entry.
type ValuationInput struct {
	SheepID            string
	ValuationDate      string
	EntryType          string
	Amount             string
	EstimatedSaleValue string
	Basis              string
}

// ValuationListParams filters the valuation ledger.
type ValuationListParams struct {
	SheepID string
	From    string
	To      string
	Limit   int
	Offset  int
}

// ListValuations returns a filtered page of valuation entries.
func (s *Service) ListValuations(ctx context.Context, params ValuationListParams) ([]api.LivestockValuation, int, error) {
	query := s.client.LivestockValuation.Query()
	if value := trim(params.SheepID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, 0, &ValidationError{Fields: map[string]string{"sheep_id": "无效的羊只编号"}}
		}
		query = query.Where(livestockvaluation.SheepIDEQ(id))
	}
	if value := trim(params.From); value != "" {
		if !validDate(value) {
			return nil, 0, &ValidationError{Fields: map[string]string{"from": "开始日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(livestockvaluation.ValuationDateGTE(value))
	}
	if value := trim(params.To); value != "" {
		if !validDate(value) {
			return nil, 0, &ValidationError{Fields: map[string]string{"to": "结束日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(livestockvaluation.ValuationDateLTE(value))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count livestock valuations: %w", err)
	}
	q := query.WithSheep().
		Order(ent.Desc(livestockvaluation.FieldValuationDate), ent.Desc(livestockvaluation.FieldCreatedAt))
	if params.Limit > 0 {
		q = q.Limit(params.Limit).Offset(params.Offset)
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list livestock valuations: %w", err)
	}
	out := make([]api.LivestockValuation, 0, len(rows))
	for _, row := range rows {
		out = append(out, toValuation(row))
	}
	return out, total, nil
}

// CreateValuation appends a manual, purchase, self-raised or accumulated value
// entry. Write-offs happen automatically when sheep leave the flock.
func (s *Service) CreateValuation(ctx context.Context, actorID string, in ValuationInput) (api.LivestockValuation, error) {
	fields := map[string]string{}
	sheepID, err := uuid.Parse(trim(in.SheepID))
	if err != nil {
		fields["sheep_id"] = "请选择羊只"
	}
	date := trim(in.ValuationDate)
	if !validDate(date) {
		fields["valuation_date"] = "估值日期格式必须为 YYYY-MM-DD"
	}
	entryType := livestockvaluation.EntryType(trim(in.EntryType))
	if entryType == "" {
		entryType = livestockvaluation.EntryTypeManualAdjustment
	}
	switch entryType {
	case livestockvaluation.EntryTypePurchase, livestockvaluation.EntryTypeSelfRaised,
		livestockvaluation.EntryTypeCostAccumulation, livestockvaluation.EntryTypeManualAdjustment:
	default:
		fields["entry_type"] = "估值类型不正确"
	}
	amount, err := domain.ParseMoney(in.Amount)
	if err != nil {
		fields["amount"] = "金额格式不正确，最多两位小数"
	} else if amount == 0 {
		fields["amount"] = "金额不能为 0"
	} else if entryType != livestockvaluation.EntryTypeManualAdjustment && amount < 0 {
		fields["amount"] = "该估值类型金额必须大于 0"
	}
	estimateRaw := trim(in.EstimatedSaleValue)
	var estimate *int64
	if estimateRaw != "" {
		parsed, err := domain.ParseMoney(estimateRaw)
		if err != nil || parsed < 0 {
			fields["estimated_sale_value"] = "预计销售价值格式不正确"
		} else {
			value := int64(parsed)
			estimate = &value
		}
	}
	basis := trim(in.Basis)
	if entryType == livestockvaluation.EntryTypeManualAdjustment && basis == "" {
		fields["basis"] = "人工调整估值必须填写估值依据"
	}
	if utf8.RuneCountInString(basis) > 1000 {
		fields["basis"] = "估值依据不能超过 1000 个字符"
	}
	if len(fields) > 0 {
		return api.LivestockValuation{}, &ValidationError{Fields: fields}
	}

	var out api.LivestockValuation
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			if ent.IsNotFound(err) {
				return &ValidationError{Fields: map[string]string{"sheep_id": "羊只不存在"}}
			}
			return err
		}
		if current.Status != sheep.StatusActive {
			return ErrConflict
		}
		if err := requireOpenPeriod(ctx, tx.Client(), date); err != nil {
			return err
		}
		if err := valuation.Append(ctx, tx, sheepID, date, entryType, int64(amount), estimate, basis, "manual", actorID, nil); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, actorID, "livestock_valuation.create", "livestock_valuation", sheepID.String(), nil, map[string]any{
			"sheep_id": sheepID.String(), "entry_type": string(entryType), "amount": domain.FormatCents(int64(amount)), "basis": basis,
		}); err != nil {
			return err
		}
		row, err := tx.LivestockValuation.Query().
			Where(livestockvaluation.SheepIDEQ(sheepID)).
			WithSheep().
			Order(ent.Desc(livestockvaluation.FieldCreatedAt)).
			First(ctx)
		if err != nil {
			return fmt.Errorf("load created valuation: %w", err)
		}
		out = toValuation(row)
		return nil
	})
	return out, err
}

// SheepEconomics returns the per-animal cost, revenue, profit and book value.
func (s *Service) SheepEconomics(ctx context.Context, id string) (api.SheepEconomics, error) {
	sheepID, err := uuid.Parse(id)
	if err != nil {
		return api.SheepEconomics{}, ErrNotFound
	}
	row, err := s.client.Sheep.Query().Where(sheep.IDEQ(sheepID)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return api.SheepEconomics{}, ErrNotFound
		}
		return api.SheepEconomics{}, fmt.Errorf("load sheep economics: %w", err)
	}
	valuations, err := s.client.LivestockValuation.Query().
		Where(livestockvaluation.SheepIDEQ(sheepID)).
		Order(ent.Desc(livestockvaluation.FieldValuationDate), ent.Desc(livestockvaluation.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return api.SheepEconomics{}, fmt.Errorf("load sheep valuations: %w", err)
	}
	var bookValue int64
	var estimate *int64
	for _, entry := range valuations {
		bookValue += entry.AmountCents
	}
	// Oldest-to-newest scan for the most recent estimate.
	for i := len(valuations) - 1; i >= 0; i-- {
		entry := valuations[i]
		if entry.EstimatedSaleValueCents != 0 {
			value := entry.EstimatedSaleValueCents
			estimate = &value
		}
	}
	txns, err := withTransactionEdges(s.client.EconomicTransaction.Query().Where(
		economictransaction.And(
			economictransaction.Or(
				economictransaction.SheepIDEQ(sheepID),
				economictransaction.HasAllocationsWith(costallocation.SheepIDEQ(sheepID)),
			),
			economictransaction.StatusNEQ(economictransaction.StatusCancelled),
			economictransaction.AccountingStatusEQ(economictransaction.AccountingStatusPosted),
		),
	)).
		Order(ent.Desc(economictransaction.FieldTransactionDate), ent.Desc(economictransaction.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return api.SheepEconomics{}, fmt.Errorf("load sheep transactions: %w", err)
	}
	var totalCost, totalRevenue int64
	items := make([]api.EconomicTransaction, 0, len(txns))
	for _, txn := range txns {
		items = append(items, toTransaction(txn))
		attributed := attributedSheepCents(txn, sheepID)
		if txn.Type == economictransaction.TypeExpense {
			totalCost += attributed
		} else {
			totalRevenue += attributed
		}
	}
	valItems := make([]api.LivestockValuation, 0, len(valuations))
	for _, entry := range valuations {
		valItems = append(valItems, toValuation(entry))
	}
	out := api.SheepEconomics{
		SheepID:      row.ID.String(),
		SheepCode:    row.SheepCode,
		Status:       string(row.Status),
		BookValue:    domain.FormatCents(bookValue),
		TotalCost:    domain.FormatCents(totalCost),
		TotalRevenue: domain.FormatCents(totalRevenue),
		NetProfit:    domain.FormatCents(totalRevenue - totalCost),
		Valuations:   valItems,
		Transactions: items,
	}
	if estimate != nil {
		value := domain.FormatCents(*estimate)
		out.EstimatedSaleValue = &value
	}
	return out, nil
}

func attributedSheepCents(txn *ent.EconomicTransaction, sheepID uuid.UUID) int64 {
	if len(txn.Edges.Allocations) > 0 {
		var total int64
		for _, alloc := range txn.Edges.Allocations {
			if alloc.SheepID == sheepID {
				total += alloc.AmountCents
			}
		}
		return total
	}
	if txn.SheepID == sheepID {
		return txn.AmountCents
	}
	return 0
}

func toValuation(row *ent.LivestockValuation) api.LivestockValuation {
	out := api.LivestockValuation{
		ID:            row.ID.String(),
		SheepID:       row.SheepID.String(),
		ValuationDate: row.ValuationDate,
		EntryType:     string(row.EntryType),
		Amount:        domain.FormatCents(row.AmountCents),
		Basis:         row.Basis,
		SourceType:    row.SourceType,
		SourceID:      row.SourceID,
		CreatedAt:     row.CreatedAt.UTC(),
	}
	if row.TransactionID != uuid.Nil {
		value := row.TransactionID.String()
		out.TransactionID = &value
	}
	if row.EstimatedSaleValueCents != 0 {
		value := domain.FormatCents(row.EstimatedSaleValueCents)
		out.EstimatedSaleValue = &value
	}
	if row.Edges.Sheep != nil {
		out.Sheep = toSheepRef(row.Edges.Sheep)
	}
	return out
}
