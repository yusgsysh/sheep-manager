package economics

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/costallocation"
	"github.com/yusgsysh/sheep-manager/backend/ent/economictransaction"
	"github.com/yusgsysh/sheep-manager/backend/ent/livestockvaluation"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
)

// DashboardParams filters the economics dashboard.
type DashboardParams struct {
	From    string
	To      string
	FlockID string
	BatchID string
	Breed   string
	SheepID string
}

type economicsFilter struct {
	From    string
	To      string
	FlockID uuid.UUID
	BatchID uuid.UUID
	Breed   string
	SheepID uuid.UUID
}

func (f economicsFilter) hasDimension() bool {
	return f.FlockID != uuid.Nil || f.BatchID != uuid.Nil || f.Breed != "" || f.SheepID != uuid.Nil
}

type sheepMeta struct {
	ID                 uuid.UUID
	Code               string
	Status             sheep.Status
	FlockID            uuid.UUID
	BatchID            uuid.UUID
	Breed              string
	BirthWeightGrams   int
	CurrentWeightGrams int
}

type attributionPart struct {
	sheepID uuid.UUID
	flockID uuid.UUID
	batchID uuid.UUID
	amount  int64
}

func parseFilter(in DashboardParams) (economicsFilter, error) {
	fields := map[string]string{}
	out := economicsFilter{
		From:  trim(in.From),
		To:    trim(in.To),
		Breed: trim(in.Breed),
	}
	if out.From != "" && !validDate(out.From) {
		fields["from"] = "开始日期格式必须为 YYYY-MM-DD"
	}
	if out.To != "" && !validDate(out.To) {
		fields["to"] = "结束日期格式必须为 YYYY-MM-DD"
	}
	if out.From != "" && out.To != "" && out.From > out.To {
		fields["to"] = "结束日期不能早于开始日期"
	}
	if value := trim(in.FlockID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			fields["flock_id"] = "无效的羊群编号"
		} else {
			out.FlockID = id
		}
	}
	if value := trim(in.BatchID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			fields["batch_id"] = "无效的批次编号"
		} else {
			out.BatchID = id
		}
	}
	if value := trim(in.SheepID); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			fields["sheep_id"] = "无效的羊只编号"
		} else {
			out.SheepID = id
		}
	}
	if len(fields) > 0 {
		return out, &ValidationError{Fields: fields}
	}
	return out, nil
}

func sheepMatchesFilter(meta sheepMeta, filter economicsFilter) bool {
	if filter.SheepID != uuid.Nil && meta.ID != filter.SheepID {
		return false
	}
	if filter.FlockID != uuid.Nil && meta.FlockID != filter.FlockID {
		return false
	}
	if filter.BatchID != uuid.Nil && meta.BatchID != filter.BatchID {
		return false
	}
	if filter.Breed != "" && !strings.EqualFold(meta.Breed, filter.Breed) {
		return false
	}
	return true
}

func attributionParts(txn *ent.EconomicTransaction, sheepByID map[uuid.UUID]sheepMeta) []attributionPart {
	if len(txn.Edges.Allocations) > 0 {
		parts := make([]attributionPart, 0, len(txn.Edges.Allocations))
		for _, alloc := range txn.Edges.Allocations {
			part := attributionPart{amount: alloc.AmountCents}
			switch alloc.TargetType {
			case costallocation.TargetTypeSheep:
				part.sheepID = alloc.SheepID
				if meta, ok := sheepByID[alloc.SheepID]; ok {
					part.flockID = meta.FlockID
					part.batchID = meta.BatchID
				}
			case costallocation.TargetTypeFlock:
				part.flockID = alloc.FlockID
			case costallocation.TargetTypeBatch:
				part.batchID = alloc.BatchID
			}
			parts = append(parts, part)
		}
		return parts
	}
	if txn.SheepID != uuid.Nil {
		part := attributionPart{sheepID: txn.SheepID, amount: txn.AmountCents}
		if meta, ok := sheepByID[txn.SheepID]; ok {
			part.flockID = meta.FlockID
			part.batchID = meta.BatchID
		}
		return []attributionPart{part}
	}
	if txn.FlockID != uuid.Nil {
		return []attributionPart{{flockID: txn.FlockID, amount: txn.AmountCents}}
	}
	if txn.BatchID != uuid.Nil {
		return []attributionPart{{batchID: txn.BatchID, amount: txn.AmountCents}}
	}
	return nil
}

func partMatches(part attributionPart, sheepByID map[uuid.UUID]sheepMeta, filter economicsFilter) bool {
	if filter.SheepID != uuid.Nil && part.sheepID != filter.SheepID {
		return false
	}
	if filter.FlockID != uuid.Nil && part.flockID != filter.FlockID {
		return false
	}
	if filter.BatchID != uuid.Nil && part.batchID != filter.BatchID {
		return false
	}
	if filter.Breed != "" {
		meta, ok := sheepByID[part.sheepID]
		if !ok || !strings.EqualFold(meta.Breed, filter.Breed) {
			return false
		}
	}
	return true
}

func matchedTransactionCents(txn *ent.EconomicTransaction, sheepByID map[uuid.UUID]sheepMeta, filter economicsFilter) int64 {
	if !filter.hasDimension() {
		return txn.AmountCents
	}
	var total int64
	for _, part := range attributionParts(txn, sheepByID) {
		if partMatches(part, sheepByID, filter) {
			total += part.amount
		}
	}
	return total
}

// weightToJinMilli converts a recorded weight quantity into thousandths of a
// jin (500g). Legacy kilogram rows are converted exactly: 1 kg = 2 jin.
func weightToJinMilli(qtyMilli int64, unit string) (int64, bool) {
	switch unit {
	case "jin", "斤":
		return qtyMilli, true
	case "kg", "公斤":
		return qtyMilli * 2, true
	}
	return 0, false
}

func scaleQuantity(quantity, matched, total int64) int64 {
	if quantity == 0 || matched == 0 || total == 0 {
		return 0
	}
	if matched == total {
		return quantity
	}
	num := new(big.Int).Mul(big.NewInt(quantity), big.NewInt(matched))
	den := big.NewInt(total)
	// Preserve sign of the ratio.
	if den.Sign() < 0 {
		den.Neg(den)
	}
	q := new(big.Int).Quo(num, den)
	return q.Int64()
}

// Dashboard computes profit metrics, asset value and trend series.
func (s *Service) Dashboard(ctx context.Context, params DashboardParams) (api.EconomicsDashboard, error) {
	filter, err := parseFilter(params)
	if err != nil {
		return api.EconomicsDashboard{}, err
	}

	sheepRows, err := s.client.Sheep.Query().All(ctx)
	if err != nil {
		return api.EconomicsDashboard{}, fmt.Errorf("load sheep for economics: %w", err)
	}
	sheepByID := make(map[uuid.UUID]sheepMeta, len(sheepRows))
	matchedSheep := make([]sheepMeta, 0, len(sheepRows))
	for _, row := range sheepRows {
		meta := sheepMeta{
			ID:                 row.ID,
			Code:               row.SheepCode,
			Status:             row.Status,
			FlockID:            row.FlockID,
			BatchID:            row.BatchID,
			Breed:              row.Breed,
			BirthWeightGrams:   row.BirthWeightGrams,
			CurrentWeightGrams: row.CurrentWeightGrams,
		}
		sheepByID[row.ID] = meta
		if sheepMatchesFilter(meta, filter) {
			matchedSheep = append(matchedSheep, meta)
		}
	}
	activeSheep := 0
	for _, meta := range matchedSheep {
		if meta.Status == sheep.StatusActive {
			activeSheep++
		}
	}

	txnQuery := withTransactionEdges(s.client.EconomicTransaction.Query().Where(
		economictransaction.StatusNEQ(economictransaction.StatusCancelled),
	))
	if filter.From != "" {
		txnQuery = txnQuery.Where(economictransaction.TransactionDateGTE(filter.From))
	}
	if filter.To != "" {
		txnQuery = txnQuery.Where(economictransaction.TransactionDateLTE(filter.To))
	}
	txns, err := txnQuery.
		Order(ent.Asc(economictransaction.FieldTransactionDate), ent.Asc(economictransaction.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return api.EconomicsDashboard{}, fmt.Errorf("load transactions for dashboard: %w", err)
	}

	monthly := map[string]*monthlyAccumulator{}
	var totalRevenue, totalCost, directCost, indirectCost, feedCost int64
	var cashInflow, cashOutflow int64
	var totalJinQty, totalJinRevenue int64
	batchRevenue := map[uuid.UUID]int64{}
	batchCost := map[uuid.UUID]int64{}
	flockRevenue := map[uuid.UUID]int64{}
	flockCost := map[uuid.UUID]int64{}
	categoryCosts := map[uuid.UUID]*api.CostCategoryBreakdown{}

	for _, txn := range txns {
		matched := matchedTransactionCents(txn, sheepByID, filter)
		if matched == 0 {
			continue
		}
		if txn.PaymentStatus == economictransaction.PaymentStatusPaid {
			if txn.Type == economictransaction.TypeRevenue {
				cashInflow += matched
			} else {
				cashOutflow += matched
			}
		}
		if txn.AccountingStatus != economictransaction.AccountingStatusPosted {
			continue
		}
		monthKey := txn.TransactionDate[:7]
		acc := monthly[monthKey]
		if acc == nil {
			acc = &monthlyAccumulator{}
			monthly[monthKey] = acc
		}
		if txn.Type == economictransaction.TypeRevenue {
			totalRevenue += matched
			acc.revenue += matched
			if txn.QuantityMilli != 0 {
				qty := scaleQuantity(txn.QuantityMilli, matched, txn.AmountCents)
				acc.salesQty += qty
				acc.salesAmountWithQty += matched
				if jinQty, ok := weightToJinMilli(qty, txn.QuantityUnit); ok {
					acc.jinQty += jinQty
					acc.jinRevenue += matched
				}
			}
		} else {
			totalCost += matched
			acc.cost += matched
			kind := "direct"
			if txn.Edges.CostCategory != nil {
				kind = string(txn.Edges.CostCategory.Kind)
				if txn.Edges.CostCategory.Code == "feed" || txn.Edges.CostCategory.Code == "forage" {
					feedCost += matched
				}
				item := categoryCosts[txn.Edges.CostCategory.ID]
				if item == nil {
					item = &api.CostCategoryBreakdown{
						CategoryID: txn.Edges.CostCategory.ID.String(),
						Code:       txn.Edges.CostCategory.Code,
						Name:       txn.Edges.CostCategory.Name,
						Kind:       string(txn.Edges.CostCategory.Kind),
					}
					categoryCosts[txn.Edges.CostCategory.ID] = item
				}
				item.Amount = domain.FormatCents(mustCents(item.Amount) + matched)
			}
			if kind == "indirect" {
				indirectCost += matched
				acc.indirectCost += matched
			} else {
				directCost += matched
				acc.directCost += matched
			}
		}
		for _, part := range attributionParts(txn, sheepByID) {
			if !partMatches(part, sheepByID, filter) {
				continue
			}
			if txn.Type == economictransaction.TypeRevenue {
				if part.batchID != uuid.Nil {
					batchRevenue[part.batchID] += part.amount
				}
				if part.flockID != uuid.Nil {
					flockRevenue[part.flockID] += part.amount
				}
			} else {
				if part.batchID != uuid.Nil {
					batchCost[part.batchID] += part.amount
				}
				if part.flockID != uuid.Nil {
					flockCost[part.flockID] += part.amount
				}
			}
		}
	}

	denominator := int64(len(matchedSheep))
	var gainGrams int64
	for _, meta := range matchedSheep {
		if meta.BirthWeightGrams > 0 && meta.CurrentWeightGrams > meta.BirthWeightGrams {
			gainGrams += int64(meta.CurrentWeightGrams - meta.BirthWeightGrams)
		}
	}

	summary := api.EconomicsSummary{
		TotalRevenue:    domain.FormatCents(totalRevenue),
		TotalCost:       domain.FormatCents(totalCost),
		DirectCost:      domain.FormatCents(directCost),
		IndirectCost:    domain.FormatCents(indirectCost),
		GrossProfit:     domain.FormatCents(totalRevenue - directCost),
		NetProfit:       domain.FormatCents(totalRevenue - totalCost),
		GrossMargin:     domain.PercentDecimal(totalRevenue-directCost, totalRevenue),
		NetMargin:       domain.PercentDecimal(totalRevenue-totalCost, totalRevenue),
		CostPerSheep:    domain.MoneyPerCount(totalCost, denominator),
		RevenuePerSheep: domain.MoneyPerCount(totalRevenue, denominator),
		FeedCostRatio:   domain.PercentDecimal(feedCost, totalCost),
		CashInflow:      domain.FormatCents(cashInflow),
		CashOutflow:     domain.FormatCents(cashOutflow),
		ActiveSheep:     activeSheep,
		TotalSheep:      len(matchedSheep),
	}
	if gainGrams > 0 {
		// 1 gram = 0.002 jin, so thousandths of a jin = grams * 2.
		gainJinMilli := gainGrams * 2
		value := domain.FormatQuantity(gainJinMilli)
		summary.TotalGainJin = &value
		costPerJin := domain.RatePerUnit(totalCost, gainJinMilli)
		summary.CostPerJinGain = &costPerJin
	}
	// Derive jin totals from the monthly map so they reflect only revenue rows
	// recorded with a weight unit, never head-count sales.
	totalJinQty = 0
	totalJinRevenue = 0
	for _, acc := range monthly {
		totalJinQty += acc.jinQty
		totalJinRevenue += acc.jinRevenue
	}
	if totalJinQty > 0 {
		value := domain.RatePerUnit(totalJinRevenue, totalJinQty)
		summary.RevenuePerJin = &value
	} else {
		summary.RevenuePerJin = nil
	}

	// Current retained livestock asset value.
	activeIDs := make([]uuid.UUID, 0, activeSheep)
	for _, meta := range matchedSheep {
		if meta.Status == sheep.StatusActive {
			activeIDs = append(activeIDs, meta.ID)
		}
	}
	bookValue := int64(0)
	estimatedValue := int64(0)
	if len(activeIDs) > 0 {
		valuations, err := s.client.LivestockValuation.Query().
			Where(livestockvaluation.SheepIDIn(activeIDs...)).
			Order(ent.Asc(livestockvaluation.FieldValuationDate), ent.Asc(livestockvaluation.FieldCreatedAt)).
			All(ctx)
		if err != nil {
			return api.EconomicsDashboard{}, fmt.Errorf("load valuations for dashboard: %w", err)
		}
		estimates := map[uuid.UUID]int64{}
		for _, entry := range valuations {
			bookValue += entry.AmountCents
			if entry.EstimatedSaleValueCents != 0 {
				estimates[entry.SheepID] = entry.EstimatedSaleValueCents
			}
		}
		for _, value := range estimates {
			estimatedValue += value
		}
	}

	// Monthly trend series.
	monthKeys := monthlyRangeKeys(filter, monthly, s.settings.Today()[:7])
	monthlyItems := make([]api.MonthlyEconomics, 0, len(monthKeys))
	for _, key := range monthKeys {
		acc := monthly[key]
		if acc == nil {
			acc = &monthlyAccumulator{}
		}
		item := api.MonthlyEconomics{
			Month:           key,
			Revenue:         domain.FormatCents(acc.revenue),
			Cost:            domain.FormatCents(acc.cost),
			DirectCost:      domain.FormatCents(acc.directCost),
			IndirectCost:    domain.FormatCents(acc.indirectCost),
			Profit:          domain.FormatCents(acc.revenue - acc.cost),
			NetMargin:       domain.PercentDecimal(acc.revenue-acc.cost, acc.revenue),
			AvgCostPerSheep: domain.MoneyPerCount(acc.cost, denominator),
		}
		if acc.jinQty > 0 {
			value := domain.RatePerUnit(acc.jinRevenue, acc.jinQty)
			item.RevenuePerJin = &value
		}
		if acc.salesQty > 0 && acc.salesAmountWithQty != 0 {
			value := domain.RatePerUnit(acc.salesAmountWithQty, acc.salesQty)
			item.AvgSalePrice = &value
		}
		monthlyItems = append(monthlyItems, item)
	}

	breakdown := make([]api.CostCategoryBreakdown, 0, len(categoryCosts))
	for _, item := range categoryCosts {
		cents := mustCents(item.Amount)
		item.Amount = domain.FormatCents(cents)
		item.Percent = domain.PercentDecimal(cents, totalCost)
		breakdown = append(breakdown, *item)
	}
	sort.Slice(breakdown, func(i, j int) bool {
		left, right := mustCents(breakdown[i].Amount), mustCents(breakdown[j].Amount)
		if left == right {
			return breakdown[i].Name < breakdown[j].Name
		}
		return left > right
	})

	batchRows, err := s.client.ProductionBatch.Query().Order(ent.Desc("start_date"), ent.Asc("code")).All(ctx)
	if err != nil {
		return api.EconomicsDashboard{}, fmt.Errorf("load batches for dashboard: %w", err)
	}
	batchSheepCounts := map[uuid.UUID]int{}
	for _, meta := range sheepByID {
		if meta.BatchID != uuid.Nil {
			batchSheepCounts[meta.BatchID]++
		}
	}
	batches := make([]api.BatchProfitability, 0, len(batchRows))
	for _, row := range batchRows {
		if filter.BatchID != uuid.Nil && row.ID != filter.BatchID {
			continue
		}
		revenue := batchRevenue[row.ID]
		cost := batchCost[row.ID]
		batch := api.BatchProfitability{
			BatchID:    row.ID.String(),
			Code:       row.Code,
			Name:       row.Name,
			Status:     string(row.Status),
			StartDate:  row.StartDate,
			SheepCount: batchSheepCounts[row.ID],
			Revenue:    domain.FormatCents(revenue),
			Cost:       domain.FormatCents(cost),
			Profit:     domain.FormatCents(revenue - cost),
			ROI:        domain.PercentDecimal(revenue-cost, cost),
		}
		if row.EndDate != "" {
			end := row.EndDate
			batch.EndDate = &end
		}
		batches = append(batches, batch)
	}
	// Keep batches with activity first for useful comparison.
	sort.SliceStable(batches, func(i, j int) bool {
		li := mustCents(batches[i].Revenue) + mustCents(batches[i].Cost)
		lj := mustCents(batches[j].Revenue) + mustCents(batches[j].Cost)
		return li > lj
	})

	flockRows, err := s.client.Flock.Query().Order(ent.Asc("name")).All(ctx)
	if err != nil {
		return api.EconomicsDashboard{}, fmt.Errorf("load flocks for dashboard: %w", err)
	}
	flockSheepCounts := map[uuid.UUID]int{}
	for _, meta := range sheepByID {
		if meta.FlockID != uuid.Nil {
			flockSheepCounts[meta.FlockID]++
		}
	}
	flocks := make([]api.FlockProfitability, 0, len(flockRows))
	for _, row := range flockRows {
		if filter.FlockID != uuid.Nil && row.ID != filter.FlockID {
			continue
		}
		revenue := flockRevenue[row.ID]
		cost := flockCost[row.ID]
		flocks = append(flocks, api.FlockProfitability{
			FlockID:    row.ID.String(),
			Name:       row.Name,
			SheepCount: flockSheepCounts[row.ID],
			Revenue:    domain.FormatCents(revenue),
			Cost:       domain.FormatCents(cost),
			Profit:     domain.FormatCents(revenue - cost),
			Margin:     domain.PercentDecimal(revenue-cost, revenue),
		})
	}
	sort.SliceStable(flocks, func(i, j int) bool {
		li := mustCents(flocks[i].Revenue) + mustCents(flocks[i].Cost)
		lj := mustCents(flocks[j].Revenue) + mustCents(flocks[j].Cost)
		return li > lj
	})

	return api.EconomicsDashboard{
		From:    filter.From,
		To:      filter.To,
		Summary: summary,
		CurrentAssets: api.CurrentAssetValue{
			ActiveSheep:        activeSheep,
			BookValue:          domain.FormatCents(bookValue),
			EstimatedSaleValue: domain.FormatCents(estimatedValue),
		},
		Monthly:       monthlyItems,
		CostBreakdown: breakdown,
		Batches:       batches,
		Flocks:        flocks,
	}, nil
}

type monthlyAccumulator struct {
	revenue            int64
	cost               int64
	directCost         int64
	indirectCost       int64
	salesQty           int64
	salesAmountWithQty int64
	jinQty             int64
	jinRevenue         int64
}

func monthlyRangeKeys(filter economicsFilter, monthly map[string]*monthlyAccumulator, fallbackMonth string) []string {
	months := make([]string, 0, len(monthly))
	for month := range monthly {
		months = append(months, month)
	}
	sort.Strings(months)
	start := ""
	end := ""
	if filter.From != "" {
		start = filter.From[:7]
	} else if len(months) > 0 {
		start = months[0]
	}
	if filter.To != "" {
		end = filter.To[:7]
	} else if len(months) > 0 {
		end = months[len(months)-1]
	}
	if start == "" {
		start = fallbackMonth
	}
	if end == "" {
		end = start
	}
	if start > end {
		start, end = end, start
	}
	parsed, err := time.Parse("2006-01", start)
	if err != nil {
		return []string{start}
	}
	out := make([]string, 0, 12)
	for i := 0; i < 120; i++ {
		current := parsed.Format("2006-01")
		out = append(out, current)
		if current >= end {
			break
		}
		parsed = parsed.AddDate(0, 1, 0)
	}
	return out
}

func mustCents(value string) int64 {
	parsed, err := domain.ParseMoney(value)
	if err != nil {
		return 0
	}
	return int64(parsed)
}
