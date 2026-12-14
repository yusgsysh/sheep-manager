package economics

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes the economics HTTP endpoints.
type Handler struct {
	service *Service
}

// NewHandler builds the economics handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts economics routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/economics/categories", h.categories)
	group.POST("/economics/cost-categories", h.createCostCategory)
	group.POST("/economics/revenue-categories", h.createRevenueCategory)

	group.GET("/economics/flocks", h.listFlocks)
	group.POST("/economics/flocks", h.createFlock)
	group.PATCH("/economics/flocks/:id", h.updateFlock)

	group.GET("/economics/batches", h.listBatches)
	group.POST("/economics/batches", h.createBatch)
	group.PATCH("/economics/batches/:id", h.updateBatch)

	group.GET("/economics/transactions", h.listTransactions)
	group.POST("/economics/transactions", h.createTransaction)
	group.GET("/economics/transactions/:id", h.getTransaction)
	group.PATCH("/economics/transactions/:id", h.updateTransaction)
	group.POST("/economics/transactions/:id/reverse", h.reverseTransaction)
	group.POST("/economics/transactions/:id/cancel", h.cancelTransaction)

	group.GET("/economics/export/transactions", h.exportTransactions)
	group.POST("/economics/import/transactions", h.importTransactions)

	group.GET("/economics/valuations", h.listValuations)
	group.POST("/economics/valuations", h.createValuation)

	group.GET("/economics/periods", h.listPeriods)
	group.POST("/economics/periods/close", h.closePeriod)
	group.POST("/economics/periods/:id/reopen", h.reopenPeriod)

	group.GET("/economics/dashboard", h.dashboard)
	group.GET("/economics/sheep/:id", h.sheepEconomics)
}

type categoryRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (h *Handler) categories(c *gin.Context) {
	cost, revenue, err := h.service.Categories(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"cost_categories": cost, "revenue_categories": revenue})
}

func (h *Handler) createCostCategory(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateCostCategory(c.Request.Context(), auth.AdminID(c), CategoryInput{Name: req.Name, Kind: req.Kind})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) createRevenueCategory(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateRevenueCategory(c.Request.Context(), auth.AdminID(c), CategoryInput{Name: req.Name, Kind: req.Kind})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

type flockRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	Notes    string `json:"notes"`
	Active   *bool  `json:"active"`
}

func (h *Handler) listFlocks(c *gin.Context) {
	items, err := h.service.ListFlocks(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) createFlock(c *gin.Context) {
	var req flockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateFlock(c.Request.Context(), auth.AdminID(c), FlockInput{
		Name: req.Name, Location: req.Location, Notes: req.Notes, Active: req.Active,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) updateFlock(c *gin.Context) {
	var req flockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.UpdateFlock(c.Request.Context(), auth.AdminID(c), c.Param("id"), FlockInput{
		Name: req.Name, Location: req.Location, Notes: req.Notes, Active: req.Active,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type batchRequest struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
	Notes     string `json:"notes"`
}

func (h *Handler) listBatches(c *gin.Context) {
	items, err := h.service.ListBatches(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) createBatch(c *gin.Context) {
	var req batchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateBatch(c.Request.Context(), auth.AdminID(c), BatchInput{
		Code: req.Code, Name: req.Name, StartDate: req.StartDate, EndDate: req.EndDate, Status: req.Status, Notes: req.Notes,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) updateBatch(c *gin.Context) {
	var req batchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.UpdateBatch(c.Request.Context(), auth.AdminID(c), c.Param("id"), BatchInput{
		Code: req.Code, Name: req.Name, StartDate: req.StartDate, EndDate: req.EndDate, Status: req.Status, Notes: req.Notes,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type allocationRequest struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Amount     string `json:"amount"`
	Note       string `json:"note"`
}

type autoAllocationRequest struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type transactionRequest struct {
	Type              string                 `json:"type"`
	CostCategoryID    string                 `json:"cost_category_id"`
	RevenueCategoryID string                 `json:"revenue_category_id"`
	Amount            string                 `json:"amount"`
	TransactionDate   string                 `json:"transaction_date"`
	Quantity          string                 `json:"quantity"`
	QuantityUnit      string                 `json:"quantity_unit"`
	UnitPrice         string                 `json:"unit_price"`
	Description       string                 `json:"description"`
	Notes             string                 `json:"notes"`
	Supplier          string                 `json:"supplier"`
	Buyer             string                 `json:"buyer"`
	DocumentRef       string                 `json:"document_ref"`
	AccountingStatus  string                 `json:"accounting_status"`
	PaymentStatus     string                 `json:"payment_status"`
	PaymentDate       string                 `json:"payment_date"`
	Recurrence        string                 `json:"recurrence"`
	RecurrenceEndDate string                 `json:"recurrence_end_date"`
	SheepID           string                 `json:"sheep_id"`
	FlockID           string                 `json:"flock_id"`
	BatchID           string                 `json:"batch_id"`
	SourceType        string                 `json:"source_type"`
	SourceID          string                 `json:"source_id"`
	Allocations       []allocationRequest    `json:"allocations"`
	AutoAllocate      *autoAllocationRequest `json:"auto_allocate"`
}

func (req transactionRequest) toInput() TransactionInput {
	in := TransactionInput{
		Type:              req.Type,
		CostCategoryID:    req.CostCategoryID,
		RevenueCategoryID: req.RevenueCategoryID,
		Amount:            req.Amount,
		TransactionDate:   req.TransactionDate,
		Quantity:          req.Quantity,
		QuantityUnit:      req.QuantityUnit,
		UnitPrice:         req.UnitPrice,
		Description:       req.Description,
		Notes:             req.Notes,
		Supplier:          req.Supplier,
		Buyer:             req.Buyer,
		DocumentRef:       req.DocumentRef,
		AccountingStatus:  req.AccountingStatus,
		PaymentStatus:     req.PaymentStatus,
		PaymentDate:       req.PaymentDate,
		Recurrence:        req.Recurrence,
		RecurrenceEndDate: req.RecurrenceEndDate,
		SheepID:           req.SheepID,
		FlockID:           req.FlockID,
		BatchID:           req.BatchID,
		SourceType:        req.SourceType,
		SourceID:          req.SourceID,
	}
	for _, alloc := range req.Allocations {
		in.Allocations = append(in.Allocations, AllocationInput(alloc))
	}
	if req.AutoAllocate != nil {
		in.AutoAllocate = &AutoAllocationInput{TargetType: req.AutoAllocate.TargetType, TargetID: req.AutoAllocate.TargetID}
	}
	return in
}

func listParams(c *gin.Context) TransactionListParams {
	return TransactionListParams{
		Type:       c.Query("type"),
		Status:     c.Query("status"),
		CategoryID: c.Query("category_id"),
		From:       c.Query("from"),
		To:         c.Query("to"),
		SheepID:    c.Query("sheep_id"),
		FlockID:    c.Query("flock_id"),
		BatchID:    c.Query("batch_id"),
		Query:      c.Query("q"),
		Limit:      httpx.Limit(c.Query("limit"), 50, 200),
		Offset:     httpx.Offset(c.Query("offset")),
	}
}

func (h *Handler) listTransactions(c *gin.Context) {
	params := listParams(c)
	items, total, err := h.service.ListTransactions(c.Request.Context(), params)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.EconomicTransaction]{
		Items: items, Total: total, Limit: params.Limit, Offset: params.Offset,
	})
}

func (h *Handler) createTransaction(c *gin.Context) {
	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateTransaction(c.Request.Context(), auth.AdminID(c), req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) getTransaction(c *gin.Context) {
	out, err := h.service.GetTransaction(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) updateTransaction(c *gin.Context) {
	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.UpdateTransaction(c.Request.Context(), auth.AdminID(c), c.Param("id"), req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type reverseRequest struct {
	Date   string `json:"date"`
	Reason string `json:"reason"`
}

func (h *Handler) reverseTransaction(c *gin.Context) {
	var req reverseRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.ReverseTransaction(c.Request.Context(), auth.AdminID(c), c.Param("id"), ReverseInput{Date: req.Date, Reason: req.Reason})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) cancelTransaction(c *gin.Context) {
	out, err := h.service.CancelTransaction(c.Request.Context(), auth.AdminID(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) exportTransactions(c *gin.Context) {
	params := listParams(c)
	params.Limit = 0
	params.Offset = 0
	data, err := h.service.ExportTransactionsCSV(c.Request.Context(), params)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="economics-transactions.csv"`)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}

type importRequest struct {
	CSV string `json:"csv"`
}

func (h *Handler) importTransactions(c *gin.Context) {
	var req importRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	if strings.TrimSpace(req.CSV) == "" {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请选择 CSV 文件或粘贴 CSV 内容")
		return
	}
	result, err := h.service.ImportTransactionsCSV(c.Request.Context(), auth.AdminID(c), req.CSV)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

type valuationRequest struct {
	SheepID            string `json:"sheep_id"`
	ValuationDate      string `json:"valuation_date"`
	EntryType          string `json:"entry_type"`
	Amount             string `json:"amount"`
	EstimatedSaleValue string `json:"estimated_sale_value"`
	Basis              string `json:"basis"`
}

func (h *Handler) listValuations(c *gin.Context) {
	params := ValuationListParams{
		SheepID: c.Query("sheep_id"),
		From:    c.Query("from"),
		To:      c.Query("to"),
		Limit:   httpx.Limit(c.Query("limit"), 50, 200),
		Offset:  httpx.Offset(c.Query("offset")),
	}
	items, total, err := h.service.ListValuations(c.Request.Context(), params)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.LivestockValuation]{
		Items: items, Total: total, Limit: params.Limit, Offset: params.Offset,
	})
}

func (h *Handler) createValuation(c *gin.Context) {
	var req valuationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.CreateValuation(c.Request.Context(), auth.AdminID(c), ValuationInput{
		SheepID: req.SheepID, ValuationDate: req.ValuationDate, EntryType: req.EntryType,
		Amount: req.Amount, EstimatedSaleValue: req.EstimatedSaleValue, Basis: req.Basis,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) listPeriods(c *gin.Context) {
	items, err := h.service.ListPeriods(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type closePeriodRequest struct {
	Month string `json:"month"`
	Notes string `json:"notes"`
}

func (h *Handler) closePeriod(c *gin.Context) {
	var req closePeriodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.ClosePeriod(c.Request.Context(), auth.AdminID(c), req.Month, req.Notes)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) reopenPeriod(c *gin.Context) {
	out, err := h.service.ReopenPeriod(c.Request.Context(), auth.AdminID(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) dashboard(c *gin.Context) {
	out, err := h.service.Dashboard(c.Request.Context(), DashboardParams{
		From:    c.Query("from"),
		To:      c.Query("to"),
		FlockID: c.Query("flock_id"),
		BatchID: c.Query("batch_id"),
		Breed:   c.Query("breed"),
		SheepID: c.Query("sheep_id"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) sheepEconomics(c *gin.Context) {
	out, err := h.service.SheepEconomics(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func writeError(c *gin.Context, err error) {
	var validation *ValidationError
	switch {
	case errors.As(err, &validation):
		httpx.ValidationError(c, validation.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(c, http.StatusNotFound, "not_found", "记录不存在")
	case errors.Is(err, ErrPeriodClosed):
		httpx.Error(c, http.StatusConflict, "period_closed", "该会计期间已关账，不能修改或新增记录")
	case errors.Is(err, ErrConflict):
		httpx.Error(c, http.StatusConflict, "conflict", "当前状态不允许该操作")
	default:
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "服务器处理失败")
	}
}
