package economics

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

// AllocationInput is one explicit allocation target for a cost transaction.
type AllocationInput struct {
	TargetType string
	TargetID   string
	Amount     string
	Note       string
}

// AutoAllocationInput splits a cost evenly across the active sheep of a flock
// or batch before creating per-sheep allocations.
type AutoAllocationInput struct {
	TargetType string
	TargetID   string
}

// TransactionInput is the create/update payload for a cost or revenue record.
type TransactionInput struct {
	Type              string
	CostCategoryID    string
	RevenueCategoryID string
	Amount            string
	TransactionDate   string
	Quantity          string
	QuantityUnit      string
	UnitPrice         string
	Description       string
	Notes             string
	Supplier          string
	Buyer             string
	DocumentRef       string
	AccountingStatus  string
	PaymentStatus     string
	PaymentDate       string
	Recurrence        string
	RecurrenceEndDate string
	SheepID           string
	FlockID           string
	BatchID           string
	SourceType        string
	SourceID          string
	Allocations       []AllocationInput
	AutoAllocate      *AutoAllocationInput
}

// TransactionListParams filters the ledger.
type TransactionListParams struct {
	Type       string
	Status     string
	CategoryID string
	From       string
	To         string
	SheepID    string
	FlockID    string
	BatchID    string
	Query      string
	Limit      int
	Offset     int
}

type allocationSpec struct {
	targetType costallocation.TargetType
	sheepID    *uuid.UUID
	flockID    *uuid.UUID
	batchID    *uuid.UUID
	amount     int64
	note       string
}

type validatedTransaction struct {
	kind              economictransaction.Type
	costCategory      *ent.CostCategory
	revenueCategory   *ent.RevenueCategory
	amount            int64
	date              string
	quantity          int64
	quantityUnit      string
	unitPrice         int64
	description       string
	notes             string
	supplier          string
	buyer             string
	documentRef       string
	accountingStatus  economictransaction.AccountingStatus
	paymentStatus     economictransaction.PaymentStatus
	paymentDate       string
	recurrence        economictransaction.Recurrence
	recurrenceEndDate string
	sheepID           *uuid.UUID
	flockID           *uuid.UUID
	batchID           *uuid.UUID
	sourceType        string
	sourceID          string
	allocations       []allocationSpec
}

func parseOptionalUUID(raw string, field string, fields map[string]string) *uuid.UUID {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		fields[field] = "无效的编号"
		return nil
	}
	return &id
}

func validateTransactionTx(ctx context.Context, tx *ent.Tx, in TransactionInput) (validatedTransaction, error) {
	fields := map[string]string{}
	out := validatedTransaction{}
	kind := economictransaction.Type(trim(in.Type))
	if kind != economictransaction.TypeExpense && kind != economictransaction.TypeRevenue {
		fields["type"] = "类型必须为 expense 或 revenue"
	}
	out.kind = kind

	amount, err := domain.ParseMoney(in.Amount)
	if err != nil {
		fields["amount"] = "金额格式不正确，最多两位小数"
	} else if amount <= 0 {
		fields["amount"] = "金额必须大于 0"
	}
	out.amount = int64(amount)

	date := trim(in.TransactionDate)
	if !validDate(date) {
		fields["transaction_date"] = "交易日期格式必须为 YYYY-MM-DD"
	}
	out.date = date

	if q := trim(in.Quantity); q != "" {
		parsed, err := domain.ParseQuantity(q)
		if err != nil || parsed < 0 {
			fields["quantity"] = "数量格式不正确，最多三位小数"
		} else {
			out.quantity = parsed
		}
	}
	if u := trim(in.QuantityUnit); utf8.RuneCountInString(u) > 20 {
		fields["quantity_unit"] = "单位不能超过 20 个字符"
	} else {
		out.quantityUnit = u
	}
	if p := trim(in.UnitPrice); p != "" {
		parsed, err := domain.ParseMoney(p)
		if err != nil || parsed < 0 {
			fields["unit_price"] = "单价格式不正确，最多两位小数"
		} else {
			out.unitPrice = int64(parsed)
		}
	}
	// Unify weight quantities on jin (500g). Legacy kg inputs are accepted and
	// converted exactly (1 kg = 2 jin), including a per-kg unit price.
	switch strings.ToLower(out.quantityUnit) {
	case "jin", "斤":
		out.quantityUnit = "jin"
	case "kg", "公斤":
		out.quantityUnit = "jin"
		out.quantity *= 2
		if out.unitPrice > 0 {
			out.unitPrice = (out.unitPrice + 1) / 2
		}
	case "g", "克":
		out.quantityUnit = "jin"
		if out.quantity > 0 {
			out.quantity = (out.quantity + 250) / 500
		}
		if out.unitPrice > 0 {
			out.unitPrice *= 500
		}
	}
	if utf8.RuneCountInString(trim(in.Description)) > 255 {
		fields["description"] = "摘要不能超过 255 个字符"
	}
	out.description = trim(in.Description)
	out.notes = trim(in.Notes)
	out.supplier = trim(in.Supplier)
	out.buyer = trim(in.Buyer)
	out.documentRef = trim(in.DocumentRef)
	out.sourceType = trim(in.SourceType)
	out.sourceID = trim(in.SourceID)

	accounting := economictransaction.AccountingStatus(trim(in.AccountingStatus))
	if accounting == "" {
		accounting = economictransaction.AccountingStatusPosted
	}
	if accounting != economictransaction.AccountingStatusPosted && accounting != economictransaction.AccountingStatusPending {
		fields["accounting_status"] = "核算状态必须为 pending 或 posted"
	}
	out.accountingStatus = accounting

	payment := economictransaction.PaymentStatus(trim(in.PaymentStatus))
	if payment == "" {
		payment = economictransaction.PaymentStatusPaid
	}
	if payment != economictransaction.PaymentStatusPaid && payment != economictransaction.PaymentStatusUnpaid {
		fields["payment_status"] = "收付状态必须为 paid 或 unpaid"
	}
	out.paymentStatus = payment
	out.paymentDate = trim(in.PaymentDate)
	if out.paymentDate != "" && !validDate(out.paymentDate) {
		fields["payment_date"] = "收付日期格式必须为 YYYY-MM-DD"
	}

	recurrence := economictransaction.Recurrence(trim(in.Recurrence))
	if recurrence == "" {
		recurrence = economictransaction.RecurrenceOneTime
	}
	if recurrence != economictransaction.RecurrenceOneTime && recurrence != economictransaction.RecurrenceMonthly &&
		recurrence != economictransaction.RecurrenceQuarterly && recurrence != economictransaction.RecurrenceYearly {
		fields["recurrence"] = "周期类型不正确"
	}
	out.recurrence = recurrence
	out.recurrenceEndDate = trim(in.RecurrenceEndDate)
	if recurrence != economictransaction.RecurrenceOneTime {
		if out.recurrenceEndDate == "" {
			fields["recurrence_end_date"] = "周期性支出必须填写结束日期"
		} else if !validDate(out.recurrenceEndDate) {
			fields["recurrence_end_date"] = "结束日期格式必须为 YYYY-MM-DD"
		} else if validDate(date) && out.recurrenceEndDate < date {
			fields["recurrence_end_date"] = "结束日期不能早于发生日期"
		}
	} else if out.recurrenceEndDate != "" && !validDate(out.recurrenceEndDate) {
		fields["recurrence_end_date"] = "结束日期格式必须为 YYYY-MM-DD"
	}

	// Category and type consistency.
	if kind == economictransaction.TypeExpense {
		ref := trim(in.CostCategoryID)
		if ref == "" {
			fields["cost_category_id"] = "请选择成本分类"
		} else {
			category, err := lookupCostCategory(ctx, tx.Client(), ref)
			if err != nil {
				if errors.Is(err, ErrNotFound) {
					fields["cost_category_id"] = "成本分类不存在"
				} else {
					return out, err
				}
			} else {
				out.costCategory = category
			}
		}
	} else if kind == economictransaction.TypeRevenue {
		ref := trim(in.RevenueCategoryID)
		if ref == "" {
			fields["revenue_category_id"] = "请选择收入分类"
		} else {
			category, err := lookupRevenueCategory(ctx, tx.Client(), ref)
			if err != nil {
				if errors.Is(err, ErrNotFound) {
					fields["revenue_category_id"] = "收入分类不存在"
				} else {
					return out, err
				}
			} else {
				out.revenueCategory = category
			}
		}
	}

	out.sheepID = parseOptionalUUID(in.SheepID, "sheep_id", fields)
	out.flockID = parseOptionalUUID(in.FlockID, "flock_id", fields)
	out.batchID = parseOptionalUUID(in.BatchID, "batch_id", fields)
	targetCount := 0
	if out.sheepID != nil {
		targetCount++
	}
	if out.flockID != nil {
		targetCount++
	}
	if out.batchID != nil {
		targetCount++
	}
	if targetCount > 1 {
		fields["target"] = "直接归属只能选择羊只、羊群或批次之一"
	}
	if out.sheepID != nil {
		if _, err := tx.Sheep.Get(ctx, *out.sheepID); err != nil {
			if ent.IsNotFound(err) {
				fields["sheep_id"] = "羊只不存在"
				out.sheepID = nil
			} else {
				return out, err
			}
		}
	}
	if out.flockID != nil {
		if _, err := tx.Flock.Get(ctx, *out.flockID); err != nil {
			if ent.IsNotFound(err) {
				fields["flock_id"] = "羊群不存在"
				out.flockID = nil
			} else {
				return out, err
			}
		}
	}
	if out.batchID != nil {
		if _, err := tx.ProductionBatch.Get(ctx, *out.batchID); err != nil {
			if ent.IsNotFound(err) {
				fields["batch_id"] = "批次不存在"
				out.batchID = nil
			} else {
				return out, err
			}
		}
	}

	hasManual := len(in.Allocations) > 0
	hasAuto := in.AutoAllocate != nil
	if hasManual && hasAuto {
		fields["allocations"] = "手动分摊和自动平均分摊不能同时使用"
	}
	if (hasManual || hasAuto) && targetCount > 0 {
		fields["allocations"] = "使用分摊时不能再设置直接归属"
	}
	if (hasManual || hasAuto) && kind != economictransaction.TypeExpense {
		fields["allocations"] = "只有成本支出支持分摊"
	}

	if hasManual {
		seen := map[string]bool{}
		var total int64
		specs := make([]allocationSpec, 0, len(in.Allocations))
		for index, item := range in.Allocations {
			prefix := fmt.Sprintf("allocations.%d", index)
			targetType := costallocation.TargetType(trim(item.TargetType))
			if targetType != costallocation.TargetTypeSheep && targetType != costallocation.TargetTypeFlock &&
				targetType != costallocation.TargetTypeBatch {
				fields[prefix+".target_type"] = "分摊对象必须为 sheep、flock 或 batch"
				continue
			}
			targetID, err := uuid.Parse(trim(item.TargetID))
			if err != nil {
				fields[prefix+".target_id"] = "分摊对象不存在"
				continue
			}
			key := string(targetType) + ":" + targetID.String()
			if seen[key] {
				fields[prefix+".target_id"] = "同一分摊对象不能重复"
				continue
			}
			seen[key] = true
			part, err := domain.ParseMoney(item.Amount)
			if err != nil || part <= 0 {
				fields[prefix+".amount"] = "分摊金额必须大于 0 且最多两位小数"
				continue
			}
			spec := allocationSpec{targetType: targetType, amount: int64(part), note: trim(item.Note)}
			switch targetType {
			case costallocation.TargetTypeSheep:
				if _, err := tx.Sheep.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields[prefix+".target_id"] = "羊只不存在"
						continue
					}
					return out, err
				}
				spec.sheepID = &targetID
			case costallocation.TargetTypeFlock:
				if _, err := tx.Flock.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields[prefix+".target_id"] = "羊群不存在"
						continue
					}
					return out, err
				}
				spec.flockID = &targetID
			case costallocation.TargetTypeBatch:
				if _, err := tx.ProductionBatch.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields[prefix+".target_id"] = "批次不存在"
						continue
					}
					return out, err
				}
				spec.batchID = &targetID
			}
			total += int64(part)
			specs = append(specs, spec)
		}
		if len(fields) == 0 && total != int64(amount) {
			fields["allocations"] = "分摊金额合计必须等于交易总金额"
		}
		out.allocations = specs
	}

	if hasAuto {
		auto := in.AutoAllocate
		targetType := costallocation.TargetType(trim(auto.TargetType))
		targetID, err := uuid.Parse(trim(auto.TargetID))
		if err != nil {
			fields["auto_allocate.target_id"] = "分摊对象不存在"
		} else {
			switch targetType {
			case costallocation.TargetTypeSheep:
				if _, err := tx.Sheep.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields["auto_allocate.target_id"] = "羊只不存在"
					} else {
						return out, err
					}
				} else {
					out.allocations = []allocationSpec{{targetType: costallocation.TargetTypeSheep, sheepID: &targetID, amount: int64(amount), note: "自动分摊"}}
				}
			case costallocation.TargetTypeFlock:
				if _, err := tx.Flock.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields["auto_allocate.target_id"] = "羊群不存在"
					} else {
						return out, err
					}
				} else {
					members, err := tx.Sheep.Query().
						Where(sheep.FlockIDEQ(targetID), sheep.StatusEQ(sheep.StatusActive)).
						Order(ent.Asc(sheep.FieldSheepCode)).
						IDs(ctx)
					if err != nil {
						return out, err
					}
					if len(members) == 0 {
						fields["auto_allocate.target_id"] = "目标羊群没有在养羊只可供分摊"
					} else {
						parts, err := domain.SplitEven(int64(amount), len(members))
						if err != nil {
							return out, err
						}
						for i, member := range members {
							id := member
							out.allocations = append(out.allocations, allocationSpec{
								targetType: costallocation.TargetTypeSheep,
								sheepID:    &id,
								amount:     parts[i],
								note:       "按羊群成员平均分摊",
							})
						}
					}
				}
			case costallocation.TargetTypeBatch:
				if _, err := tx.ProductionBatch.Get(ctx, targetID); err != nil {
					if ent.IsNotFound(err) {
						fields["auto_allocate.target_id"] = "批次不存在"
					} else {
						return out, err
					}
				} else {
					members, err := tx.Sheep.Query().
						Where(sheep.BatchIDEQ(targetID), sheep.StatusEQ(sheep.StatusActive)).
						Order(ent.Asc(sheep.FieldSheepCode)).
						IDs(ctx)
					if err != nil {
						return out, err
					}
					if len(members) == 0 {
						fields["auto_allocate.target_id"] = "目标批次没有在养羊只可供分摊"
					} else {
						parts, err := domain.SplitEven(int64(amount), len(members))
						if err != nil {
							return out, err
						}
						for i, member := range members {
							id := member
							out.allocations = append(out.allocations, allocationSpec{
								targetType: costallocation.TargetTypeSheep,
								sheepID:    &id,
								amount:     parts[i],
								note:       "按批次成员平均分摊",
							})
						}
					}
				}
			default:
				fields["auto_allocate.target_type"] = "自动分摊对象必须为 sheep、flock 或 batch"
			}
		}
	}

	if len(fields) > 0 {
		return out, &ValidationError{Fields: fields}
	}
	return out, nil
}

func recurrenceDates(start, end string, recurrence economictransaction.Recurrence) ([]string, error) {
	dates := []string{start}
	if recurrence == economictransaction.RecurrenceOneTime {
		return dates, nil
	}
	months := 1
	switch recurrence {
	case economictransaction.RecurrenceQuarterly:
		months = 3
	case economictransaction.RecurrenceYearly:
		months = 12
	}
	startTime, err := domain.ParseDate(start)
	if err != nil {
		return nil, err
	}
	current := startTime
	for i := 0; i < 120; i++ {
		current = current.AddDate(0, months, 0)
		next := domain.FormatDate(current)
		if next > end {
			return dates, nil
		}
		dates = append(dates, next)
	}
	return nil, &ValidationError{Fields: map[string]string{"recurrence_end_date": "周期生成次数不能超过 120 次"}}
}

func createTransactionRow(ctx context.Context, tx *ent.Tx, actorID string, base validatedTransaction, date string, groupID *uuid.UUID, notesOverride string) (*ent.EconomicTransaction, error) {
	if err := requireOpenPeriod(ctx, tx.Client(), date); err != nil {
		return nil, err
	}
	builder := tx.EconomicTransaction.Create().
		SetType(base.kind).
		SetAmountCents(base.amount).
		SetTransactionDate(date).
		SetQuantityMilli(base.quantity).
		SetUnitPriceCents(base.unitPrice).
		SetAccountingStatus(base.accountingStatus).
		SetPaymentStatus(base.paymentStatus).
		SetRecurrence(base.recurrence)
	if base.costCategory != nil {
		builder = builder.SetCostCategoryID(base.costCategory.ID)
	}
	if base.revenueCategory != nil {
		builder = builder.SetRevenueCategoryID(base.revenueCategory.ID)
	}
	if base.sheepID != nil {
		builder = builder.SetSheepID(*base.sheepID)
	}
	if base.flockID != nil {
		builder = builder.SetFlockID(*base.flockID)
	}
	if base.batchID != nil {
		builder = builder.SetBatchID(*base.batchID)
	}
	if base.quantityUnit != "" {
		builder = builder.SetQuantityUnit(base.quantityUnit)
	}
	if base.description != "" {
		builder = builder.SetDescription(base.description)
	}
	notes := notesOverride
	if notes == "" {
		notes = base.notes
	}
	if notes != "" {
		builder = builder.SetNotes(notes)
	}
	if base.supplier != "" {
		builder = builder.SetSupplier(base.supplier)
	}
	if base.buyer != "" {
		builder = builder.SetBuyer(base.buyer)
	}
	if base.documentRef != "" {
		builder = builder.SetDocumentRef(base.documentRef)
	}
	if base.paymentDate != "" {
		builder = builder.SetPaymentDate(base.paymentDate)
	}
	if base.recurrenceEndDate != "" {
		builder = builder.SetRecurrenceEndDate(base.recurrenceEndDate)
	}
	if groupID != nil {
		builder = builder.SetRecurrenceGroupID(*groupID)
	}
	if base.sourceType != "" {
		builder = builder.SetSourceType(base.sourceType)
	}
	if base.sourceID != "" {
		builder = builder.SetSourceID(base.sourceID)
	}
	row, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create economic transaction: %w", err)
	}
	for _, spec := range base.allocations {
		ab := tx.CostAllocation.Create().
			SetTransactionID(row.ID).
			SetTargetType(spec.targetType).
			SetAmountCents(spec.amount)
		if spec.sheepID != nil {
			ab = ab.SetSheepID(*spec.sheepID)
		}
		if spec.flockID != nil {
			ab = ab.SetFlockID(*spec.flockID)
		}
		if spec.batchID != nil {
			ab = ab.SetBatchID(*spec.batchID)
		}
		if spec.note != "" {
			ab = ab.SetNote(spec.note)
		}
		if _, err := ab.Save(ctx); err != nil {
			return nil, fmt.Errorf("create cost allocation: %w", err)
		}
	}
	if err := syncTransactionValuation(ctx, tx, row, base.allocations); err != nil {
		return nil, err
	}
	if err := audit.Record(ctx, tx, actorID, "economic_transaction.create", "economic_transaction", row.ID.String(), nil, map[string]any{
		"type":             string(row.Type),
		"amount":           domain.FormatCents(row.AmountCents),
		"transaction_date": row.TransactionDate,
		"status":           string(row.Status),
	}); err != nil {
		return nil, err
	}
	return row, nil
}

// CreateTransaction creates one transaction, or all occurrences of a recurring
// expense, atomically.
func (s *Service) CreateTransaction(ctx context.Context, actorID string, in TransactionInput) (api.EconomicTransaction, error) {
	var out api.EconomicTransaction
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		base, err := validateTransactionTx(ctx, tx, in)
		if err != nil {
			return err
		}
		dates, err := recurrenceDates(base.date, base.recurrenceEndDate, base.recurrence)
		if err != nil {
			return err
		}
		var groupID *uuid.UUID
		if len(dates) > 1 {
			id := uuid.New()
			groupID = &id
		}
		var first *ent.EconomicTransaction
		for _, date := range dates {
			row, err := createTransactionRow(ctx, tx, actorID, base, date, groupID, "")
			if err != nil {
				return err
			}
			if first == nil {
				first = row
			}
		}
		out, err = loadTransaction(ctx, tx.Client(), first.ID.String())
		return err
	})
	return out, err
}

func syncTransactionValuation(ctx context.Context, tx *ent.Tx, row *ent.EconomicTransaction, specs []allocationSpec) error {
	if row.Type != economictransaction.TypeExpense || row.AccountingStatus != economictransaction.AccountingStatusPosted {
		return nil
	}
	if row.Status == economictransaction.StatusCancelled {
		return nil
	}
	amounts := map[uuid.UUID]int64{}
	if len(specs) > 0 {
		for _, spec := range specs {
			if spec.targetType == costallocation.TargetTypeSheep && spec.sheepID != nil {
				amounts[*spec.sheepID] += spec.amount
			}
		}
	} else if row.SheepID != uuid.Nil {
		amounts[row.SheepID] += row.AmountCents
	}
	if len(amounts) == 0 {
		return nil
	}
	entryType := livestockvaluation.EntryTypeCostAccumulation
	basis := "成本自动归集"
	if row.ReversalOfID != uuid.Nil {
		entryType = livestockvaluation.EntryTypeReversal
		basis = "交易冲销"
	} else if row.CostCategoryID != uuid.Nil {
		category, err := tx.CostCategory.Get(ctx, row.CostCategoryID)
		if err != nil {
			return fmt.Errorf("load cost category for valuation: %w", err)
		}
		if category.Code == "purchase" {
			entryType = livestockvaluation.EntryTypePurchase
			basis = "购羊成本资本化"
		} else {
			basis = "成本自动归集：" + category.Name
		}
	}
	if row.Description != "" {
		basis += "（" + row.Description + "）"
	}
	txnID := row.ID
	for sheepID, cents := range amounts {
		if cents == 0 {
			continue
		}
		current, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			return fmt.Errorf("load sheep for valuation: %w", err)
		}
		if current.Status != sheep.StatusActive {
			continue
		}
		if err := valuation.Append(ctx, tx, sheepID, row.TransactionDate, entryType, cents, nil, basis, "economic_transaction", row.ID.String(), &txnID); err != nil {
			return err
		}
	}
	return nil
}

func reverseValuationEntries(ctx context.Context, tx *ent.Tx, entries []*ent.LivestockValuation, date, basis string) error {
	amounts := map[uuid.UUID]int64{}
	for _, entry := range entries {
		amounts[entry.SheepID] += entry.AmountCents
	}
	for sheepID, cents := range amounts {
		if cents == 0 {
			continue
		}
		current, err := tx.Sheep.Get(ctx, sheepID)
		if err != nil {
			return fmt.Errorf("load sheep for valuation reversal: %w", err)
		}
		if current.Status != sheep.StatusActive {
			continue
		}
		txnID := uuid.Nil
		if entries[0].TransactionID != uuid.Nil {
			txnID = entries[0].TransactionID
		}
		var txnPtr *uuid.UUID
		if txnID != uuid.Nil {
			txnPtr = &txnID
		}
		if err := valuation.Append(ctx, tx, sheepID, date, livestockvaluation.EntryTypeReversal, -cents, nil, basis, "economic_transaction", "", txnPtr); err != nil {
			return err
		}
	}
	return nil
}

// UpdateTransaction edits an active transaction and re-syncs allocations and
// biological asset value. Reversed or cancelled rows are immutable history.
func (s *Service) UpdateTransaction(ctx context.Context, actorID, id string, in TransactionInput) (api.EconomicTransaction, error) {
	txnID, err := uuid.Parse(id)
	if err != nil {
		return api.EconomicTransaction{}, ErrNotFound
	}
	var out api.EconomicTransaction
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.EconomicTransaction.Get(ctx, txnID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if current.Status != economictransaction.StatusActive || current.ReversalOfID != uuid.Nil {
			return ErrConflict
		}
		if err := requireOpenPeriod(ctx, tx.Client(), current.TransactionDate); err != nil {
			return err
		}
		base, err := validateTransactionTx(ctx, tx, in)
		if err != nil {
			return err
		}
		if err := requireOpenPeriod(ctx, tx.Client(), base.date); err != nil {
			return err
		}
		oldEntries, err := tx.LivestockValuation.Query().
			Where(livestockvaluation.TransactionIDEQ(txnID)).
			All(ctx)
		if err != nil {
			return err
		}
		if err := reverseValuationEntries(ctx, tx, oldEntries, current.TransactionDate, "交易修改冲回"); err != nil {
			return err
		}
		if _, err := tx.CostAllocation.Delete().Where(costallocation.TransactionIDEQ(txnID)).Exec(ctx); err != nil {
			return fmt.Errorf("replace allocations: %w", err)
		}
		builder := tx.EconomicTransaction.UpdateOneID(txnID).
			SetType(base.kind).
			SetAmountCents(base.amount).
			SetTransactionDate(base.date).
			SetQuantityMilli(base.quantity).
			SetUnitPriceCents(base.unitPrice).
			SetAccountingStatus(base.accountingStatus).
			SetPaymentStatus(base.paymentStatus).
			SetRecurrence(base.recurrence)
		if base.costCategory != nil {
			builder = builder.SetCostCategoryID(base.costCategory.ID).ClearRevenueCategoryID()
		} else {
			builder = builder.ClearCostCategoryID()
		}
		if base.revenueCategory != nil {
			builder = builder.SetRevenueCategoryID(base.revenueCategory.ID).ClearCostCategoryID()
		} else {
			builder = builder.ClearRevenueCategoryID()
		}
		if base.description != "" {
			builder = builder.SetDescription(base.description)
		} else {
			builder = builder.ClearDescription()
		}
		if base.notes != "" {
			builder = builder.SetNotes(base.notes)
		} else {
			builder = builder.ClearNotes()
		}
		if base.supplier != "" {
			builder = builder.SetSupplier(base.supplier)
		} else {
			builder = builder.ClearSupplier()
		}
		if base.buyer != "" {
			builder = builder.SetBuyer(base.buyer)
		} else {
			builder = builder.ClearBuyer()
		}
		if base.documentRef != "" {
			builder = builder.SetDocumentRef(base.documentRef)
		} else {
			builder = builder.ClearDocumentRef()
		}
		if base.quantityUnit != "" {
			builder = builder.SetQuantityUnit(base.quantityUnit)
		} else {
			builder = builder.ClearQuantityUnit()
		}
		if base.paymentDate != "" {
			builder = builder.SetPaymentDate(base.paymentDate)
		} else {
			builder = builder.ClearPaymentDate()
		}
		if base.recurrenceEndDate != "" {
			builder = builder.SetRecurrenceEndDate(base.recurrenceEndDate)
		} else {
			builder = builder.ClearRecurrenceEndDate()
		}
		if base.sourceType != "" {
			builder = builder.SetSourceType(base.sourceType)
		} else {
			builder = builder.ClearSourceType()
		}
		if base.sourceID != "" {
			builder = builder.SetSourceID(base.sourceID)
		} else {
			builder = builder.ClearSourceID()
		}
		if base.sheepID != nil {
			builder = builder.SetSheepID(*base.sheepID).ClearFlockID().ClearBatchID()
		} else {
			builder = builder.ClearSheepID()
		}
		if base.flockID != nil {
			builder = builder.SetFlockID(*base.flockID).ClearSheepID().ClearBatchID()
		} else if base.sheepID == nil {
			builder = builder.ClearFlockID()
		}
		if base.batchID != nil {
			builder = builder.SetBatchID(*base.batchID).ClearSheepID().ClearFlockID()
		} else if base.sheepID == nil && base.flockID == nil {
			builder = builder.ClearBatchID()
		}
		updated, err := builder.Save(ctx)
		if err != nil {
			return fmt.Errorf("update economic transaction: %w", err)
		}
		for _, spec := range base.allocations {
			ab := tx.CostAllocation.Create().
				SetTransactionID(updated.ID).
				SetTargetType(spec.targetType).
				SetAmountCents(spec.amount)
			if spec.sheepID != nil {
				ab = ab.SetSheepID(*spec.sheepID)
			}
			if spec.flockID != nil {
				ab = ab.SetFlockID(*spec.flockID)
			}
			if spec.batchID != nil {
				ab = ab.SetBatchID(*spec.batchID)
			}
			if spec.note != "" {
				ab = ab.SetNote(spec.note)
			}
			if _, err := ab.Save(ctx); err != nil {
				return fmt.Errorf("create cost allocation: %w", err)
			}
		}
		if err := syncTransactionValuation(ctx, tx, updated, base.allocations); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, actorID, "economic_transaction.update", "economic_transaction", id, map[string]any{
			"type":             string(current.Type),
			"amount":           domain.FormatCents(current.AmountCents),
			"transaction_date": current.TransactionDate,
		}, map[string]any{
			"type":             string(updated.Type),
			"amount":           domain.FormatCents(updated.AmountCents),
			"transaction_date": updated.TransactionDate,
		}); err != nil {
			return err
		}
		out, err = loadTransaction(ctx, tx.Client(), id)
		return err
	})
	return out, err
}

// ReverseInput optionally moves the reversing entry to another open date and
// records a reason.
type ReverseInput struct {
	Date   string
	Reason string
}

// ReverseTransaction posts a negated correcting entry and marks the original
// reversed. Nothing is deleted, preserving a complete audit trail.
func (s *Service) ReverseTransaction(ctx context.Context, actorID, id string, in ReverseInput) (api.EconomicTransaction, error) {
	txnID, err := uuid.Parse(id)
	if err != nil {
		return api.EconomicTransaction{}, ErrNotFound
	}
	var out api.EconomicTransaction
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		original, err := tx.EconomicTransaction.Get(ctx, txnID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if original.Status != economictransaction.StatusActive || original.ReversalOfID != uuid.Nil {
			return ErrConflict
		}
		if err := requireOpenPeriod(ctx, tx.Client(), original.TransactionDate); err != nil {
			return err
		}
		date := trim(in.Date)
		if date == "" {
			date = original.TransactionDate
		}
		if !validDate(date) {
			return &ValidationError{Fields: map[string]string{"date": "冲销日期格式必须为 YYYY-MM-DD"}}
		}
		if err := requireOpenPeriod(ctx, tx.Client(), date); err != nil {
			return err
		}
		reason := trim(in.Reason)
		notes := "冲销原记录"
		if reason != "" {
			notes += "：" + reason
		}
		reversalBuilder := tx.EconomicTransaction.Create().
			SetType(original.Type).
			SetAmountCents(-original.AmountCents).
			SetTransactionDate(date).
			SetQuantityMilli(-original.QuantityMilli).
			SetUnitPriceCents(original.UnitPriceCents).
			SetStatus(economictransaction.StatusActive).
			SetAccountingStatus(original.AccountingStatus).
			SetPaymentStatus(original.PaymentStatus).
			SetRecurrence(economictransaction.RecurrenceOneTime).
			SetReversalOfID(original.ID).
			SetNotes(notes)
		if original.CostCategoryID != uuid.Nil {
			reversalBuilder = reversalBuilder.SetCostCategoryID(original.CostCategoryID)
		}
		if original.RevenueCategoryID != uuid.Nil {
			reversalBuilder = reversalBuilder.SetRevenueCategoryID(original.RevenueCategoryID)
		}
		if original.SheepID != uuid.Nil {
			reversalBuilder = reversalBuilder.SetSheepID(original.SheepID)
		}
		if original.FlockID != uuid.Nil {
			reversalBuilder = reversalBuilder.SetFlockID(original.FlockID)
		}
		if original.BatchID != uuid.Nil {
			reversalBuilder = reversalBuilder.SetBatchID(original.BatchID)
		}
		if original.QuantityUnit != "" {
			reversalBuilder = reversalBuilder.SetQuantityUnit(original.QuantityUnit)
		}
		if original.Description != "" {
			reversalBuilder = reversalBuilder.SetDescription(original.Description)
		}
		if original.Supplier != "" {
			reversalBuilder = reversalBuilder.SetSupplier(original.Supplier)
		}
		if original.Buyer != "" {
			reversalBuilder = reversalBuilder.SetBuyer(original.Buyer)
		}
		if original.DocumentRef != "" {
			reversalBuilder = reversalBuilder.SetDocumentRef(original.DocumentRef)
		}
		if original.PaymentDate != "" {
			reversalBuilder = reversalBuilder.SetPaymentDate(original.PaymentDate)
		}
		if original.SourceType != "" {
			reversalBuilder = reversalBuilder.SetSourceType(original.SourceType)
		}
		if original.SourceID != "" {
			reversalBuilder = reversalBuilder.SetSourceID(original.SourceID)
		}
		reversal, err := reversalBuilder.Save(ctx)
		if err != nil {
			return fmt.Errorf("create reversal: %w", err)
		}
		origAllocations, err := tx.CostAllocation.Query().Where(costallocation.TransactionIDEQ(txnID)).All(ctx)
		if err != nil {
			return err
		}
		specs := make([]allocationSpec, 0, len(origAllocations))
		for _, alloc := range origAllocations {
			spec := allocationSpec{
				targetType: alloc.TargetType,
				amount:     -alloc.AmountCents,
				note:       alloc.Note,
			}
			if alloc.SheepID != uuid.Nil {
				id := alloc.SheepID
				spec.sheepID = &id
			}
			if alloc.FlockID != uuid.Nil {
				id := alloc.FlockID
				spec.flockID = &id
			}
			if alloc.BatchID != uuid.Nil {
				id := alloc.BatchID
				spec.batchID = &id
			}
			ab := tx.CostAllocation.Create().
				SetTransactionID(reversal.ID).
				SetTargetType(alloc.TargetType).
				SetAmountCents(-alloc.AmountCents)
			if alloc.SheepID != uuid.Nil {
				ab = ab.SetSheepID(alloc.SheepID)
			}
			if alloc.FlockID != uuid.Nil {
				ab = ab.SetFlockID(alloc.FlockID)
			}
			if alloc.BatchID != uuid.Nil {
				ab = ab.SetBatchID(alloc.BatchID)
			}
			if alloc.Note != "" {
				ab = ab.SetNote(alloc.Note)
			}
			if _, err := ab.Save(ctx); err != nil {
				return fmt.Errorf("create reversal allocation: %w", err)
			}
			specs = append(specs, spec)
		}
		if _, err := tx.EconomicTransaction.UpdateOneID(txnID).
			SetStatus(economictransaction.StatusReversed).
			SetReversedAt(s.nowUTC()).
			Save(ctx); err != nil {
			return fmt.Errorf("mark original reversed: %w", err)
		}
		if err := syncTransactionValuation(ctx, tx, reversal, specs); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, actorID, "economic_transaction.reverse", "economic_transaction", id, map[string]any{
			"status": string(economictransaction.StatusActive),
		}, map[string]any{
			"status":      string(economictransaction.StatusReversed),
			"reversal_id": reversal.ID.String(),
			"date":        date,
			"reason":      reason,
		}); err != nil {
			return err
		}
		out, err = loadTransaction(ctx, tx.Client(), reversal.ID.String())
		return err
	})
	return out, err
}

// CancelTransaction voids an active transaction and reverses any asset value
// it accumulated. The row stays for history with status cancelled.
func (s *Service) CancelTransaction(ctx context.Context, actorID, id string) (api.EconomicTransaction, error) {
	txnID, err := uuid.Parse(id)
	if err != nil {
		return api.EconomicTransaction{}, ErrNotFound
	}
	var out api.EconomicTransaction
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		current, err := tx.EconomicTransaction.Get(ctx, txnID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if current.Status != economictransaction.StatusActive || current.ReversalOfID != uuid.Nil {
			return ErrConflict
		}
		if err := requireOpenPeriod(ctx, tx.Client(), current.TransactionDate); err != nil {
			return err
		}
		entries, err := tx.LivestockValuation.Query().Where(livestockvaluation.TransactionIDEQ(txnID)).All(ctx)
		if err != nil {
			return err
		}
		if err := reverseValuationEntries(ctx, tx, entries, current.TransactionDate, "交易作废冲回"); err != nil {
			return err
		}
		if _, err := tx.EconomicTransaction.UpdateOneID(txnID).
			SetStatus(economictransaction.StatusCancelled).
			Save(ctx); err != nil {
			return fmt.Errorf("cancel transaction: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "economic_transaction.cancel", "economic_transaction", id, map[string]any{
			"status": string(current.Status),
		}, map[string]any{
			"status": string(economictransaction.StatusCancelled),
		}); err != nil {
			return err
		}
		out, err = loadTransaction(ctx, tx.Client(), id)
		return err
	})
	return out, err
}

func withTransactionEdges(q *ent.EconomicTransactionQuery) *ent.EconomicTransactionQuery {
	return q.
		WithCostCategory().
		WithRevenueCategory().
		WithSheep().
		WithFlock().
		WithBatch().
		WithAllocations(func(aq *ent.CostAllocationQuery) {
			aq.WithSheep().WithFlock().WithBatch()
		})
}

func transactionQuery(ctx context.Context, client *ent.Client, params TransactionListParams) (*ent.EconomicTransactionQuery, error) {
	query := client.EconomicTransaction.Query()
	if value := trim(params.Type); value != "" {
		if value != string(economictransaction.TypeExpense) && value != string(economictransaction.TypeRevenue) {
			return nil, &ValidationError{Fields: map[string]string{"type": "类型必须为 expense 或 revenue"}}
		}
		query = query.Where(economictransaction.TypeEQ(economictransaction.Type(value)))
	}
	if value := trim(params.Status); value != "" {
		query = query.Where(economictransaction.StatusEQ(economictransaction.Status(value)))
	}
	if value := trim(params.CategoryID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, &ValidationError{Fields: map[string]string{"category_id": "无效的分类编号"}}
		}
		query = query.Where(economictransaction.Or(
			economictransaction.CostCategoryIDEQ(id),
			economictransaction.RevenueCategoryIDEQ(id),
		))
	}
	if value := trim(params.From); value != "" {
		if !validDate(value) {
			return nil, &ValidationError{Fields: map[string]string{"from": "开始日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(economictransaction.TransactionDateGTE(value))
	}
	if value := trim(params.To); value != "" {
		if !validDate(value) {
			return nil, &ValidationError{Fields: map[string]string{"to": "结束日期格式必须为 YYYY-MM-DD"}}
		}
		query = query.Where(economictransaction.TransactionDateLTE(value))
	}
	if value := trim(params.SheepID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, &ValidationError{Fields: map[string]string{"sheep_id": "无效的羊只编号"}}
		}
		query = query.Where(economictransaction.Or(
			economictransaction.SheepIDEQ(id),
			economictransaction.HasAllocationsWith(costallocation.SheepIDEQ(id)),
		))
	}
	if value := trim(params.FlockID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, &ValidationError{Fields: map[string]string{"flock_id": "无效的羊群编号"}}
		}
		query = query.Where(economictransaction.Or(
			economictransaction.FlockIDEQ(id),
			economictransaction.HasSheepWith(sheep.FlockIDEQ(id)),
			economictransaction.HasAllocationsWith(costallocation.Or(
				costallocation.FlockIDEQ(id),
				costallocation.HasSheepWith(sheep.FlockIDEQ(id)),
			)),
		))
	}
	if value := trim(params.BatchID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, &ValidationError{Fields: map[string]string{"batch_id": "无效的批次编号"}}
		}
		query = query.Where(economictransaction.Or(
			economictransaction.BatchIDEQ(id),
			economictransaction.HasSheepWith(sheep.BatchIDEQ(id)),
			economictransaction.HasAllocationsWith(costallocation.Or(
				costallocation.BatchIDEQ(id),
				costallocation.HasSheepWith(sheep.BatchIDEQ(id)),
			)),
		))
	}
	if value := trim(params.Query); value != "" {
		query = query.Where(economictransaction.Or(
			economictransaction.DescriptionContainsFold(value),
			economictransaction.SupplierContainsFold(value),
			economictransaction.BuyerContainsFold(value),
			economictransaction.DocumentRefContainsFold(value),
			economictransaction.NotesContainsFold(value),
		))
	}
	return query, nil
}

// ListTransactions returns a filtered page of the ledger.
func (s *Service) ListTransactions(ctx context.Context, params TransactionListParams) ([]api.EconomicTransaction, int, error) {
	query, err := transactionQuery(ctx, s.client, params)
	if err != nil {
		return nil, 0, err
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count economic transactions: %w", err)
	}
	q := withTransactionEdges(query.Clone()).
		Order(ent.Desc(economictransaction.FieldTransactionDate), ent.Desc(economictransaction.FieldCreatedAt))
	if params.Limit > 0 {
		q = q.Limit(params.Limit).Offset(params.Offset)
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list economic transactions: %w", err)
	}
	out := make([]api.EconomicTransaction, 0, len(rows))
	for _, row := range rows {
		out = append(out, toTransaction(row))
	}
	return out, total, nil
}

// GetTransaction returns one ledger row with allocations.
func (s *Service) GetTransaction(ctx context.Context, id string) (api.EconomicTransaction, error) {
	return loadTransaction(ctx, s.client, id)
}

func loadTransaction(ctx context.Context, client *ent.Client, id string) (api.EconomicTransaction, error) {
	txnID, err := uuid.Parse(id)
	if err != nil {
		return api.EconomicTransaction{}, ErrNotFound
	}
	row, err := withTransactionEdges(client.EconomicTransaction.Query()).
		Where(economictransaction.IDEQ(txnID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return api.EconomicTransaction{}, ErrNotFound
		}
		return api.EconomicTransaction{}, fmt.Errorf("load economic transaction: %w", err)
	}
	return toTransaction(row), nil
}

func toTransaction(row *ent.EconomicTransaction) api.EconomicTransaction {
	out := api.EconomicTransaction{
		ID:                row.ID.String(),
		Type:              string(row.Type),
		Amount:            domain.FormatCents(row.AmountCents),
		TransactionDate:   row.TransactionDate,
		Quantity:          domain.FormatQuantity(row.QuantityMilli),
		QuantityUnit:      row.QuantityUnit,
		UnitPrice:         domain.FormatCents(row.UnitPriceCents),
		Description:       row.Description,
		Notes:             row.Notes,
		Supplier:          row.Supplier,
		Buyer:             row.Buyer,
		DocumentRef:       row.DocumentRef,
		Status:            string(row.Status),
		AccountingStatus:  string(row.AccountingStatus),
		PaymentStatus:     string(row.PaymentStatus),
		PaymentDate:       row.PaymentDate,
		Recurrence:        string(row.Recurrence),
		RecurrenceEndDate: row.RecurrenceEndDate,
		SourceType:        row.SourceType,
		SourceID:          row.SourceID,
		Allocations:       make([]api.CostAllocation, 0, len(row.Edges.Allocations)),
		CreatedAt:         row.CreatedAt.UTC(),
		UpdatedAt:         row.UpdatedAt.UTC(),
	}
	if row.CostCategoryID != uuid.Nil && row.Edges.CostCategory != nil {
		cat := toCostCategory(row.Edges.CostCategory)
		out.CostCategory = &cat
	}
	if row.RevenueCategoryID != uuid.Nil && row.Edges.RevenueCategory != nil {
		cat := toRevenueCategory(row.Edges.RevenueCategory)
		out.RevenueCategory = &cat
	}
	if row.SheepID != uuid.Nil && row.Edges.Sheep != nil {
		out.Sheep = toSheepRef(row.Edges.Sheep)
	}
	if row.FlockID != uuid.Nil && row.Edges.Flock != nil {
		out.Flock = &api.FlockRef{ID: row.Edges.Flock.ID.String(), Name: row.Edges.Flock.Name}
	}
	if row.BatchID != uuid.Nil && row.Edges.Batch != nil {
		out.Batch = &api.BatchRef{
			ID:     row.Edges.Batch.ID.String(),
			Code:   row.Edges.Batch.Code,
			Name:   row.Edges.Batch.Name,
			Status: string(row.Edges.Batch.Status),
		}
	}
	if row.RecurrenceGroupID != uuid.Nil {
		value := row.RecurrenceGroupID.String()
		out.RecurrenceGroupID = &value
	}
	if row.ReversalOfID != uuid.Nil {
		value := row.ReversalOfID.String()
		out.ReversalOfID = &value
	}
	if !row.ReversedAt.IsZero() {
		value := row.ReversedAt.UTC()
		out.ReversedAt = &value
	}
	for _, alloc := range row.Edges.Allocations {
		item := api.CostAllocation{
			ID:         alloc.ID.String(),
			TargetType: string(alloc.TargetType),
			Amount:     domain.FormatCents(alloc.AmountCents),
			Note:       alloc.Note,
			CreatedAt:  alloc.CreatedAt.UTC(),
		}
		if alloc.SheepID != uuid.Nil {
			value := alloc.SheepID.String()
			item.SheepID = &value
			if alloc.Edges.Sheep != nil {
				item.SheepCode = alloc.Edges.Sheep.SheepCode
			}
		}
		if alloc.FlockID != uuid.Nil {
			value := alloc.FlockID.String()
			item.FlockID = &value
			if alloc.Edges.Flock != nil {
				item.FlockName = alloc.Edges.Flock.Name
			}
		}
		if alloc.BatchID != uuid.Nil {
			value := alloc.BatchID.String()
			item.BatchID = &value
			if alloc.Edges.Batch != nil {
				item.BatchCode = alloc.Edges.Batch.Code
			}
		}
		out.Allocations = append(out.Allocations, item)
	}
	return out
}

func toSheepRef(row *ent.Sheep) *api.SheepRef {
	return &api.SheepRef{
		ID:        row.ID.String(),
		SheepCode: row.SheepCode,
		Name:      row.Name,
		Sex:       string(row.Sex),
		Status:    string(row.Status),
	}
}
