package api

import "time"

// CostCategory is a direct or indirect cost classification.
type CostCategory struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	IsSystem  bool   `json:"is_system"`
	Active    bool   `json:"active"`
	SortOrder int    `json:"sort_order"`
}

// RevenueCategory is an operating income classification.
type RevenueCategory struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsSystem  bool   `json:"is_system"`
	Active    bool   `json:"active"`
	SortOrder int    `json:"sort_order"`
}

// FlockRef is the compact flock representation embedded in economic records.
type FlockRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// BatchRef is the compact batch representation embedded in economic records.
type BatchRef struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Flock is a costing and reporting group of sheep.
type Flock struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Location   string    `json:"location,omitempty"`
	Notes      string    `json:"notes,omitempty"`
	Active     bool      `json:"active"`
	SheepCount int       `json:"sheep_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ProductionBatch is a bounded production cohort.
type ProductionBatch struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	StartDate  string    `json:"start_date"`
	EndDate    *string   `json:"end_date"`
	Status     string    `json:"status"`
	Notes      string    `json:"notes,omitempty"`
	SheepCount int       `json:"sheep_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CostAllocation is one cost split target.
type CostAllocation struct {
	ID         string    `json:"id"`
	TargetType string    `json:"target_type"`
	SheepID    *string   `json:"sheep_id,omitempty"`
	SheepCode  string    `json:"sheep_code,omitempty"`
	FlockID    *string   `json:"flock_id,omitempty"`
	FlockName  string    `json:"flock_name,omitempty"`
	BatchID    *string   `json:"batch_id,omitempty"`
	BatchCode  string    `json:"batch_code,omitempty"`
	Amount     string    `json:"amount"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// EconomicTransaction is one cost or revenue ledger row.
type EconomicTransaction struct {
	ID                string           `json:"id"`
	Type              string           `json:"type"`
	CostCategory      *CostCategory    `json:"cost_category,omitempty"`
	RevenueCategory   *RevenueCategory `json:"revenue_category,omitempty"`
	Amount            string           `json:"amount"`
	TransactionDate   string           `json:"transaction_date"`
	Quantity          string           `json:"quantity"`
	QuantityUnit      string           `json:"quantity_unit,omitempty"`
	UnitPrice         string           `json:"unit_price"`
	Description       string           `json:"description,omitempty"`
	Notes             string           `json:"notes,omitempty"`
	Supplier          string           `json:"supplier,omitempty"`
	Buyer             string           `json:"buyer,omitempty"`
	DocumentRef       string           `json:"document_ref,omitempty"`
	Status            string           `json:"status"`
	AccountingStatus  string           `json:"accounting_status"`
	PaymentStatus     string           `json:"payment_status"`
	PaymentDate       string           `json:"payment_date,omitempty"`
	Recurrence        string           `json:"recurrence"`
	RecurrenceGroupID *string          `json:"recurrence_group_id,omitempty"`
	RecurrenceEndDate string           `json:"recurrence_end_date,omitempty"`
	ReversalOfID      *string          `json:"reversal_of_id,omitempty"`
	ReversedAt        *time.Time       `json:"reversed_at,omitempty"`
	Sheep             *SheepRef        `json:"sheep,omitempty"`
	Flock             *FlockRef        `json:"flock,omitempty"`
	Batch             *BatchRef        `json:"batch,omitempty"`
	Allocations       []CostAllocation `json:"allocations"`
	SourceType        string           `json:"source_type,omitempty"`
	SourceID          string           `json:"source_id,omitempty"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

// LivestockValuation is one append-only biological asset value entry.
type LivestockValuation struct {
	ID                 string    `json:"id"`
	SheepID            string    `json:"sheep_id"`
	Sheep              *SheepRef `json:"sheep,omitempty"`
	ValuationDate      string    `json:"valuation_date"`
	EntryType          string    `json:"entry_type"`
	Amount             string    `json:"amount"`
	EstimatedSaleValue *string   `json:"estimated_sale_value,omitempty"`
	Basis              string    `json:"basis,omitempty"`
	SourceType         string    `json:"source_type,omitempty"`
	SourceID           string    `json:"source_id,omitempty"`
	TransactionID      *string   `json:"transaction_id,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// AccountingPeriod locks a YYYY-MM month once closed.
type AccountingPeriod struct {
	ID        string     `json:"id"`
	Month     string     `json:"month"`
	Status    string     `json:"status"`
	ClosedAt  *time.Time `json:"closed_at,omitempty"`
	Notes     string     `json:"notes,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// SheepEconomics is the per-animal economics card on the sheep profile.
type SheepEconomics struct {
	SheepID            string                `json:"sheep_id"`
	SheepCode          string                `json:"sheep_code"`
	Status             string                `json:"status"`
	BookValue          string                `json:"book_value"`
	EstimatedSaleValue *string               `json:"estimated_sale_value,omitempty"`
	TotalCost          string                `json:"total_cost"`
	TotalRevenue       string                `json:"total_revenue"`
	NetProfit          string                `json:"net_profit"`
	Valuations         []LivestockValuation  `json:"valuations"`
	Transactions       []EconomicTransaction `json:"transactions"`
}

// EconomicsSummary contains the headline profit and unit metrics.
type EconomicsSummary struct {
	TotalRevenue    string  `json:"total_revenue"`
	TotalCost       string  `json:"total_cost"`
	DirectCost      string  `json:"direct_cost"`
	IndirectCost    string  `json:"indirect_cost"`
	GrossProfit     string  `json:"gross_profit"`
	NetProfit       string  `json:"net_profit"`
	GrossMargin     string  `json:"gross_margin"`
	NetMargin       string  `json:"net_margin"`
	CostPerSheep    string  `json:"cost_per_sheep"`
	RevenuePerSheep string  `json:"revenue_per_sheep"`
	CostPerJinGain  *string `json:"cost_per_jin_gain"`
	RevenuePerJin   *string `json:"revenue_per_jin"`
	FeedCostRatio   string  `json:"feed_cost_ratio"`
	CashInflow      string  `json:"cash_inflow"`
	CashOutflow     string  `json:"cash_outflow"`
	ActiveSheep     int     `json:"active_sheep"`
	TotalSheep      int     `json:"total_sheep"`
	TotalGainJin    *string `json:"total_gain_jin"`
}

// CurrentAssetValue distinguishes retained livestock book value from estimates.
type CurrentAssetValue struct {
	ActiveSheep        int    `json:"active_sheep"`
	BookValue          string `json:"book_value"`
	EstimatedSaleValue string `json:"estimated_sale_value"`
}

// MonthlyEconomics is one point of the monthly trend series.
type MonthlyEconomics struct {
	Month           string  `json:"month"`
	Revenue         string  `json:"revenue"`
	Cost            string  `json:"cost"`
	DirectCost      string  `json:"direct_cost"`
	IndirectCost    string  `json:"indirect_cost"`
	Profit          string  `json:"profit"`
	NetMargin       string  `json:"net_margin"`
	AvgCostPerSheep string  `json:"avg_cost_per_sheep"`
	RevenuePerJin   *string `json:"revenue_per_jin"`
	AvgSalePrice    *string `json:"avg_sale_price"`
}

// CostCategoryBreakdown is a category slice of total cost.
type CostCategoryBreakdown struct {
	CategoryID string `json:"category_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Amount     string `json:"amount"`
	Percent    string `json:"percent"`
}

// BatchProfitability compares batches by input, output and ROI.
type BatchProfitability struct {
	BatchID    string  `json:"batch_id"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	StartDate  string  `json:"start_date"`
	EndDate    *string `json:"end_date,omitempty"`
	SheepCount int     `json:"sheep_count"`
	Revenue    string  `json:"revenue"`
	Cost       string  `json:"cost"`
	Profit     string  `json:"profit"`
	ROI        string  `json:"roi"`
}

// FlockProfitability compares flocks by revenue, cost and margin.
type FlockProfitability struct {
	FlockID    string `json:"flock_id"`
	Name       string `json:"name"`
	SheepCount int    `json:"sheep_count"`
	Revenue    string `json:"revenue"`
	Cost       string `json:"cost"`
	Profit     string `json:"profit"`
	Margin     string `json:"margin"`
}

// EconomicsDashboard is the complete economics analytics response.
type EconomicsDashboard struct {
	From          string                  `json:"from,omitempty"`
	To            string                  `json:"to,omitempty"`
	Summary       EconomicsSummary        `json:"summary"`
	CurrentAssets CurrentAssetValue       `json:"current_assets"`
	Monthly       []MonthlyEconomics      `json:"monthly"`
	CostBreakdown []CostCategoryBreakdown `json:"cost_breakdown"`
	Batches       []BatchProfitability    `json:"batches"`
	Flocks        []FlockProfitability    `json:"flocks"`
}

// CSVImportResult reports the outcome of a CSV import batch.
type CSVImportResult struct {
	Imported int      `json:"imported"`
	Errors   []string `json:"errors"`
}
