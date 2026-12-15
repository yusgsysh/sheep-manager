package economics_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/livestockvaluation"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/economics"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	sheepmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
	"github.com/yusgsysh/sheep-manager/backend/internal/valuation"
)

func newService(t *testing.T) (*ent.Client, *settings.Service, *economics.Service) {
	t.Helper()
	client, settingsService := testutil.Client(t)
	service, err := economics.NewService(context.Background(), client, settingsService)
	if err != nil {
		t.Fatalf("economics.NewService: %v", err)
	}
	return client, settingsService, service
}

func categoryIDs(t *testing.T, service *economics.Service) (map[string]string, map[string]string) {
	t.Helper()
	cost, revenue, err := service.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	costMap := map[string]string{}
	for _, item := range cost {
		costMap[item.Code] = item.ID
	}
	revMap := map[string]string{}
	for _, item := range revenue {
		revMap[item.Code] = item.ID
	}
	return costMap, revMap
}

func TestCategoriesSeededAndCustomCreated(t *testing.T) {
	_, _, service := newService(t)
	cost, revenue, err := service.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cost) != 14 || len(revenue) != 6 {
		t.Fatalf("seed counts = %d/%d, want 14/6", len(cost), len(revenue))
	}
	custom, err := service.CreateCostCategory(context.Background(), "", economics.CategoryInput{Name: "疫苗冷链", Kind: "direct"})
	if err != nil {
		t.Fatal(err)
	}
	if custom.Code == "" || !strings.HasPrefix(custom.Code, "custom_") {
		t.Fatalf("custom category = %+v", custom)
	}
	rev, err := service.CreateRevenueCategory(context.Background(), "", economics.CategoryInput{Name: "羊粪销售"})
	if err != nil || rev.Name != "羊粪销售" {
		t.Fatalf("custom revenue = %+v, %v", rev, err)
	}
}

func TestCostAccumulationDashboardAndReversal(t *testing.T) {
	ctx := context.Background()
	client, _, service := newService(t)
	costCats, revCats := categoryIDs(t, service)
	animal := testutil.Sheep(t, client, "SHEEP-E01", "一号", sheep.SexFemale, sheep.StatusActive)
	if _, err := client.Sheep.UpdateOneID(animal.ID).SetBirthWeightGrams(3000).SetCurrentWeightGrams(53000).Save(ctx); err != nil {
		t.Fatal(err)
	}

	buy, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["purchase"], Amount: "1200.00",
		TransactionDate: "2026-01-10", SheepID: animal.ID.String(), Description: "购入种羊",
	})
	if err != nil {
		t.Fatal(err)
	}
	if buy.Amount != "1200.00" || buy.CostCategory == nil || buy.CostCategory.Code != "purchase" {
		t.Fatalf("buy = %+v", buy)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "300.50",
		TransactionDate: "2026-01-15", Quantity: "100", QuantityUnit: "kg", SheepID: animal.ID.String(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["management"], Amount: "100.00",
		TransactionDate: "2026-01-20",
	}); err != nil {
		t.Fatal(err)
	}
	sale, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "revenue", RevenueCategoryID: revCats["live_sheep"], Amount: "2500.00",
		TransactionDate: "2026-02-01", SheepID: animal.ID.String(),
		Quantity: "50", QuantityUnit: "kg", UnitPrice: "50.00",
	})
	if err != nil {
		t.Fatal(err)
	}
	// 50 kg is normalized to 100 jin; 50.00 yuan/kg becomes 25.00 yuan/jin.
	if sale.UnitPrice != "25.00" || sale.Quantity != "100" || sale.QuantityUnit != "jin" {
		t.Fatalf("normalized sale = %+v", sale)
	}

	book, err := valuation.BookValue(ctx, client, animal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if book != 150050 {
		t.Fatalf("book value = %d cents, want 150050", book)
	}

	dash, err := service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalRevenue != "2500.00" || dash.Summary.TotalCost != "1600.50" {
		t.Fatalf("summary = %+v", dash.Summary)
	}
	if dash.Summary.DirectCost != "1500.50" || dash.Summary.IndirectCost != "100.00" {
		t.Fatalf("direct/indirect = %s/%s", dash.Summary.DirectCost, dash.Summary.IndirectCost)
	}
	if dash.Summary.GrossProfit != "999.50" || dash.Summary.NetProfit != "899.50" {
		t.Fatalf("profit = %s/%s", dash.Summary.GrossProfit, dash.Summary.NetProfit)
	}
	if dash.Summary.CostPerSheep != "1600.50" || dash.Summary.RevenuePerSheep != "2500.00" {
		t.Fatalf("per sheep = %s/%s", dash.Summary.CostPerSheep, dash.Summary.RevenuePerSheep)
	}
	if dash.Summary.FeedCostRatio != "18.78" {
		t.Fatalf("feed ratio = %s", dash.Summary.FeedCostRatio)
	}
	if dash.Summary.CostPerJinGain == nil || *dash.Summary.CostPerJinGain != "16.01" {
		t.Fatalf("cost per jin gain = %v", dash.Summary.CostPerJinGain)
	}
	if dash.Summary.TotalGainJin == nil || *dash.Summary.TotalGainJin != "100" {
		t.Fatalf("gain jin = %v", dash.Summary.TotalGainJin)
	}
	if dash.Summary.RevenuePerJin == nil || *dash.Summary.RevenuePerJin != "25.00" {
		t.Fatalf("revenue per jin = %v", dash.Summary.RevenuePerJin)
	}
	if dash.CurrentAssets.BookValue != "1500.50" {
		t.Fatalf("current book value = %s", dash.CurrentAssets.BookValue)
	}
	if len(dash.Monthly) < 2 || dash.Monthly[0].Month != "2026-01" || dash.Monthly[1].Month != "2026-02" {
		t.Fatalf("monthly = %+v", dash.Monthly)
	}

	// Reversal posts an equal negative entry; net profit returns to zero.
	rev, err := service.ReverseTransaction(ctx, "", buy.ID, economics.ReverseInput{Reason: "录错金额"})
	if err != nil {
		t.Fatal(err)
	}
	if rev.Amount != "-1200.00" || rev.ReversalOfID == nil || *rev.ReversalOfID != buy.ID {
		t.Fatalf("reversal = %+v", rev)
	}
	original, err := service.GetTransaction(ctx, buy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if original.Status != "reversed" || original.ReversedAt == nil {
		t.Fatalf("original after reversal = %+v", original)
	}
	book, err = valuation.BookValue(ctx, client, animal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if book != 30050 {
		t.Fatalf("book value after reversal = %d, want 30050", book)
	}
	dash, err = service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalCost != "400.50" || dash.Summary.NetProfit != "2099.50" {
		t.Fatalf("summary after reversal = %+v", dash.Summary)
	}

	// Editing a transaction replaces its valuation contribution.
	if _, err := service.UpdateTransaction(ctx, "", sale.ID, economics.TransactionInput{
		Type: "revenue", RevenueCategoryID: revCats["live_sheep"], Amount: "2600.00",
		TransactionDate: "2026-02-02", SheepID: animal.ID.String(),
	}); err != nil {
		t.Fatal(err)
	}
	updated, err := service.GetTransaction(ctx, sale.ID)
	if err != nil || updated.Amount != "2600.00" || updated.TransactionDate != "2026-02-02" {
		t.Fatalf("updated sale = %+v, %v", updated, err)
	}

	// Cancel removes a row from reports without deleting it.
	if _, err := service.CancelTransaction(ctx, "", sale.ID); err != nil {
		t.Fatal(err)
	}
	dash, err = service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalRevenue != "0.00" {
		t.Fatalf("revenue after cancel = %s", dash.Summary.TotalRevenue)
	}
}

func TestAllocationsManualAutoAndValidation(t *testing.T) {
	ctx := context.Background()
	client, _, service := newService(t)
	costCats, _ := categoryIDs(t, service)
	allocBatch, err := service.CreateBatch(ctx, "", economics.BatchInput{Code: "B-ALLOC", Name: "分摊批次", StartDate: "2026-03-01"})
	if err != nil {
		t.Fatal(err)
	}
	allocBatchID := uuid.MustParse(allocBatch.ID)
	a := testutil.Sheep(t, client, "SHEEP-A1", "甲", sheep.SexFemale, sheep.StatusActive)
	b := testutil.Sheep(t, client, "SHEEP-A2", "乙", sheep.SexFemale, sheep.StatusActive)
	c := testutil.Sheep(t, client, "SHEEP-A3", "丙", sheep.SexFemale, sheep.StatusSold)
	for _, id := range []uuid.UUID{a.ID, b.ID, c.ID} {
		if _, err := client.Sheep.UpdateOneID(id).SetBatchID(allocBatchID).Save(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Auto split 100.00 across the two active sheep: 50.00 each, not the sold one.
	auto, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "100.00",
		TransactionDate: "2026-03-01",
		AutoAllocate:    &economics.AutoAllocationInput{TargetType: "batch", TargetID: allocBatch.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(auto.Allocations) != 2 || auto.Allocations[0].Amount != "50.00" || auto.Allocations[1].Amount != "50.00" {
		t.Fatalf("auto allocations = %+v", auto.Allocations)
	}
	// Manual allocation to individual sheep without specifying the sum.
	manual, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["medicine"], Amount: "30.00",
		TransactionDate: "2026-03-02",
		Allocations: []economics.AllocationInput{
			{TargetType: "sheep", TargetID: a.ID.String(), Amount: "10.01"},
			{TargetType: "sheep", TargetID: b.ID.String(), Amount: "10.01"},
			{TargetType: "sheep", TargetID: c.ID.String(), Amount: "9.98"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(manual.Allocations) != 3 || manual.Allocations[0].SheepCode != "SHEEP-A1" {
		t.Fatalf("manual allocations = %+v", manual.Allocations)
	}
	// Sum mismatch is rejected.
	_, err = service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["medicine"], Amount: "30.00",
		TransactionDate: "2026-03-03",
		Allocations: []economics.AllocationInput{
			{TargetType: "sheep", TargetID: a.ID.String(), Amount: "10.00"},
		},
	})
	var validation *economics.ValidationError
	if !errors.As(err, &validation) || validation.Fields["allocations"] == "" {
		t.Fatalf("allocation mismatch err = %v", err)
	}
	// Per-sheep economics includes allocated cost.
	summary, err := service.SheepEconomics(ctx, a.ID.String())
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalCost != "60.01" {
		t.Fatalf("sheep cost = %s, want 60.01", summary.TotalCost)
	}
	// Batch filter dashboard attributes only sheep belonging to this batch.
	dash, err := service.Dashboard(ctx, economics.DashboardParams{BatchID: allocBatch.ID})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalCost != "130.00" {
		t.Fatalf("batch filtered cost = %s", dash.Summary.TotalCost)
	}
	// Add a second batch and verify batch ROI math.
	batch, err := service.CreateBatch(ctx, "", economics.BatchInput{Code: "B-001", Name: "育肥一批", StartDate: "2026-03-01"})
	if err != nil {
		t.Fatal(err)
	}
	_, revCats := categoryIDs(t, service)
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "revenue", RevenueCategoryID: revCats["mutton"], Amount: "200.00",
		TransactionDate: "2026-04-01", BatchID: batch.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "100.00",
		TransactionDate: "2026-04-02", BatchID: batch.ID,
	}); err != nil {
		t.Fatal(err)
	}
	dash, err = service.Dashboard(ctx, economics.DashboardParams{BatchID: batch.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(dash.Batches) != 1 || dash.Batches[0].ROI != "100.00" {
		t.Fatalf("batch ROI = %+v", dash.Batches)
	}
}

func TestRecurringTransactions(t *testing.T) {
	ctx := context.Background()
	_, _, service := newService(t)
	costCats, _ := categoryIDs(t, service)
	first, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["land_rent"], Amount: "500.00",
		TransactionDate: "2026-01-15", Recurrence: "quarterly", RecurrenceEndDate: "2026-07-15",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.Recurrence != "quarterly" || first.RecurrenceGroupID == nil {
		t.Fatalf("first recurring = %+v", first)
	}
	page, total, err := service.ListTransactions(ctx, economics.TransactionListParams{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(page) != 3 {
		t.Fatalf("recurring rows = %d/%d, want 3", total, len(page))
	}
	dates := map[string]bool{}
	for _, item := range page {
		dates[item.TransactionDate] = true
	}
	for _, want := range []string{"2026-01-15", "2026-04-15", "2026-07-15"} {
		if !dates[want] {
			t.Fatalf("missing recurring date %s in %v", want, dates)
		}
	}
	// Missing end date is a validation error.
	_, err = service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["land_rent"], Amount: "500.00",
		TransactionDate: "2026-01-15", Recurrence: "monthly",
	})
	var validation *economics.ValidationError
	if !errors.As(err, &validation) || validation.Fields["recurrence_end_date"] == "" {
		t.Fatalf("missing recurrence end err = %v", err)
	}
}

func TestPeriodCloseBlocksWritesAndReopenAllows(t *testing.T) {
	ctx := context.Background()
	_, _, service := newService(t)
	costCats, _ := categoryIDs(t, service)
	period, err := service.ClosePeriod(ctx, "", "2026-05", "月结")
	if err != nil {
		t.Fatal(err)
	}
	if period.Status != "closed" || period.ClosedAt == nil {
		t.Fatalf("period = %+v", period)
	}
	_, err = service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "10.00", TransactionDate: "2026-05-05",
	})
	if !errors.Is(err, economics.ErrPeriodClosed) {
		t.Fatalf("closed period create err = %v", err)
	}
	if _, err := service.ReopenPeriod(ctx, "", period.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "10.00", TransactionDate: "2026-05-05",
	}); err != nil {
		t.Fatalf("reopened period create: %v", err)
	}
}

func TestManualValuationAndStatusWriteOff(t *testing.T) {
	ctx := context.Background()
	client, settingsService, service := newService(t)
	costCats, _ := categoryIDs(t, service)
	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	photos := sheepmodule.NewPhotoService(client, store, 2<<20)
	sheepService := sheepmodule.NewService(client, settingsService, photos)
	created, err := sheepService.Create(ctx, "", sheepmodule.CreateInput{Sex: "female", Name: "自繁羔羊", Breed: "湖羊", BirthWeightGrams: intPtr(3000), CurrentWeightGrams: intPtr(18000)})
	if err != nil {
		t.Fatal(err)
	}
	if created.Breed != "湖羊" {
		t.Fatalf("breed = %q", created.Breed)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "200.00",
		TransactionDate: "2026-06-01", SheepID: created.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateValuation(ctx, "", economics.ValuationInput{
		SheepID: created.ID, ValuationDate: "2026-06-02", EntryType: "self_raised",
		Amount: "1200.00", EstimatedSaleValue: "2000.00", Basis: "培育成本累计",
	}); err != nil {
		t.Fatal(err)
	}
	// Manual adjustments require a basis.
	_, err = service.CreateValuation(ctx, "", economics.ValuationInput{
		SheepID: created.ID, ValuationDate: "2026-06-03", EntryType: "manual_adjustment", Amount: "10.00",
	})
	var validation *economics.ValidationError
	if !errors.As(err, &validation) || validation.Fields["basis"] == "" {
		t.Fatalf("manual adjustment without basis err = %v", err)
	}
	summary, err := service.SheepEconomics(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.BookValue != "1400.00" || summary.EstimatedSaleValue == nil || *summary.EstimatedSaleValue != "2000.00" {
		t.Fatalf("sheep economics = %+v", summary)
	}
	dash, err := service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.CurrentAssets.BookValue != "1400.00" || dash.CurrentAssets.EstimatedSaleValue != "2000.00" {
		t.Fatalf("assets = %+v", dash.CurrentAssets)
	}
	// Selling the sheep writes off the whole book value.
	changed, err := sheepService.ChangeStatus(ctx, "", created.ID, sheepmodule.StatusInput{
		Status: "sold", ChangedDate: "2026-06-10", Notes: "出栏",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed.Status != "sold" {
		t.Fatalf("changed status = %s", changed.Status)
	}
	book, err := valuation.BookValue(ctx, client, uuid.MustParse(created.ID))
	if err != nil {
		t.Fatal(err)
	}
	if book != 0 {
		t.Fatalf("book after sale = %d, want 0", book)
	}
	entries, err := client.LivestockValuation.Query().Where(livestockvaluation.SheepIDEQ(uuid.MustParse(created.ID))).All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foundWriteOff := false
	for _, entry := range entries {
		if entry.EntryType == livestockvaluation.EntryTypeWriteOff && entry.AmountCents < 0 {
			foundWriteOff = true
		}
	}
	if !foundWriteOff {
		t.Fatalf("no write-off entry in %+v", entries)
	}
	// Valuations cannot be added to a sold animal.
	_, err = service.CreateValuation(ctx, "", economics.ValuationInput{
		SheepID: created.ID, ValuationDate: "2026-06-11", EntryType: "self_raised", Amount: "10.00",
	})
	if !errors.Is(err, economics.ErrConflict) {
		t.Fatalf("valuation on sold sheep err = %v", err)
	}
	dash, err = service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.CurrentAssets.ActiveSheep != 0 || dash.CurrentAssets.BookValue != "0.00" {
		t.Fatalf("assets after sale = %+v", dash.CurrentAssets)
	}
}

func TestCSVImportExportAndFilters(t *testing.T) {
	ctx := context.Background()
	client, _, service := newService(t)
	animal := testutil.Sheep(t, client, "SHEEP-CSV", "表格羊", sheep.SexMale, sheep.StatusActive)
	header := "type,transaction_date,category_code,amount,quantity,quantity_unit,unit_price,description,supplier,buyer,document_ref,accounting_status,payment_status,payment_date,sheep_code,batch_code,source_type,source_id,notes,status"
	expenseRow := strings.Join([]string{"expense", "2026-07-01", "feed", "88.80", "20", "kg", "4.44", "玉米", "supplier-a", "", "", "posted", "paid", "2026-07-01", "SHEEP-CSV", "", "", "", "", "active"}, ",")
	revenueRow := strings.Join([]string{"revenue", "2026-07-02", "live_sheep", "900.00", "", "", "", "卖羊", "", "buyer-b", "", "posted", "paid", "", "SHEEP-CSV", "", "", "", "", "active"}, ",")
	badRow := strings.Join([]string{"expense", "2026-07-03", "missing_cat", "1.00", "", "", "", "bad", "", "", "", "posted", "paid", "", "SHEEP-CSV", "", "", "", "", "active"}, ",")
	csvText := header + "\n" + expenseRow + "\n" + revenueRow + "\n" + badRow + "\n"
	result, err := service.ImportTransactionsCSV(ctx, "", csvText)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 2 || len(result.Errors) != 1 {
		t.Fatalf("import result = %+v", result)
	}
	data, err := service.ExportTransactionsCSV(ctx, economics.TransactionListParams{})
	if err != nil {
		t.Fatal(err)
	}
	exported := string(data)
	if !strings.Contains(exported, "SHEEP-CSV") || !strings.Contains(exported, "live_sheep") {
		t.Fatalf("export missing rows: %s", exported)
	}
	dash, err := service.Dashboard(ctx, economics.DashboardParams{From: "2026-07-01", To: "2026-07-31"})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalRevenue != "900.00" || dash.Summary.TotalCost != "88.80" {
		t.Fatalf("filtered summary = %+v", dash.Summary)
	}
	if _, err := service.Dashboard(ctx, economics.DashboardParams{From: "2026-08-01", To: "2026-07-01"}); err == nil {
		t.Fatal("reversed date range should fail")
	}
	_ = animal
}

func intPtr(value int) *int { return &value }

func TestSellingSheepCreatesRevenueAndUsesJinWeight(t *testing.T) {
	ctx := context.Background()
	client, settingsService, service := newService(t)
	costCats, _ := categoryIDs(t, service)
	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	photos := sheepmodule.NewPhotoService(client, store, 2<<20)
	sheepService := sheepmodule.NewService(client, settingsService, photos)
	created, err := sheepService.Create(ctx, "", sheepmodule.CreateInput{
		Sex: "female", Name: "出售羊", Breed: "湖羊",
		BirthWeightGrams: intPtr(3000), CurrentWeightGrams: intPtr(18000),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransaction(ctx, "", economics.TransactionInput{
		Type: "expense", CostCategoryID: costCats["feed"], Amount: "200.00",
		TransactionDate: "2026-08-01", SheepID: created.ID,
	}); err != nil {
		t.Fatal(err)
	}
	changed, err := sheepService.ChangeStatus(ctx, "", created.ID, sheepmodule.StatusInput{
		Status: "sold", ChangedDate: "2026-08-15",
		SalePrice: "1500.00", SaleWeightJin: "120.5",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed.Status != "sold" {
		t.Fatalf("status = %s", changed.Status)
	}
	if changed.CurrentWeightGrams == nil || *changed.CurrentWeightGrams != 60250 {
		t.Fatalf("current weight grams = %v, want 60250", changed.CurrentWeightGrams)
	}
	sales, total, err := service.ListTransactions(ctx, economics.TransactionListParams{Type: "revenue"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(sales) != 1 {
		t.Fatalf("revenue rows = %d/%d, want 1", len(sales), total)
	}
	sale := sales[0]
	if sale.Amount != "1500.00" || sale.Quantity != "120.5" || sale.QuantityUnit != "jin" {
		t.Fatalf("sale transaction = %+v", sale)
	}
	if sale.RevenueCategory == nil || sale.RevenueCategory.Code != "live_sheep" ||
		sale.Sheep == nil || sale.Sheep.ID != created.ID ||
		sale.SourceType != "sheep" || sale.SourceID != created.ID {
		t.Fatalf("sale linkage = %+v", sale)
	}
	summary, err := service.SheepEconomics(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.BookValue != "0.00" || summary.TotalCost != "200.00" || summary.TotalRevenue != "1500.00" || summary.NetProfit != "1300.00" {
		t.Fatalf("sheep economics after sale = %+v", summary)
	}
	dash, err := service.Dashboard(ctx, economics.DashboardParams{})
	if err != nil {
		t.Fatal(err)
	}
	if dash.Summary.TotalRevenue != "1500.00" || dash.Summary.TotalCost != "200.00" || dash.Summary.NetProfit != "1300.00" {
		t.Fatalf("dashboard summary = %+v", dash.Summary)
	}
	// 1500 yuan / 120.5 jin = 12.45 yuan per jin.
	if dash.Summary.RevenuePerJin == nil || *dash.Summary.RevenuePerJin != "12.45" {
		t.Fatalf("revenue per jin = %v, want 12.45", dash.Summary.RevenuePerJin)
	}
	// Invalid sale fields are rejected without changing status.
	second, err := sheepService.Create(ctx, "", sheepmodule.CreateInput{Sex: "male"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = sheepService.ChangeStatus(ctx, "", second.ID, sheepmodule.StatusInput{
		Status: "sold", ChangedDate: "2026-08-15", SalePrice: "0", SaleWeightJin: "100",
	})
	var validation *sheepmodule.ValidationError
	if !errors.As(err, &validation) || validation.Fields["sale_price"] == "" {
		t.Fatalf("invalid sale price err = %v", err)
	}
	stillActive, err := sheepService.Get(ctx, second.ID)
	if err != nil || stillActive.Status != "active" {
		t.Fatalf("sheep status changed on validation failure: %+v, %v", stillActive, err)
	}
}
