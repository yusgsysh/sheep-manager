package breeding

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes breeding endpoints.
type Handler struct {
	service *Service
}

// NewHandler builds the breeding handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts breeding routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/breeding", h.list)
	group.POST("/breeding", h.create)
	group.GET("/breeding/:id", h.get)
	group.POST("/breeding/:id/confirm", h.confirm)
	group.POST("/breeding/:id/not-pregnant", h.notPregnant)
	group.POST("/breeding/:id/cancel", h.cancel)
	group.PATCH("/breeding/:id/due-date", h.adjustDueDate)
}

type createRequest struct {
	SheepID       string `json:"sheep_id"`
	MatingDate    string `json:"mating_date"`
	GestationDays *int   `json:"gestation_days"`
	Notes         string `json:"notes"`
}

type adjustRequest struct {
	DueDate string `json:"due_date"`
	Reason  string `json:"reason"`
}

func (h *Handler) list(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 50, 200)
	offset := httpx.Offset(c.Query("offset"))
	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Status:  c.Query("status"),
		SheepID: c.Query("sheep_id"),
		Scope:   c.Query("scope"),
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.BreedingSummary]{Items: items, Total: total, Limit: limit, Offset: offset})
}

func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	detail, warnings, err := h.service.Create(c.Request.Context(), auth.AdminID(c), CreateInput{
		SheepID:       req.SheepID,
		MatingDate:    req.MatingDate,
		GestationDays: req.GestationDays,
		Notes:         req.Notes,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"record": detail, "warnings": warnings})
}

func (h *Handler) get(c *gin.Context) {
	detail, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) confirm(c *gin.Context) {
	detail, err := h.service.Confirm(c.Request.Context(), auth.AdminID(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) notPregnant(c *gin.Context) {
	detail, err := h.service.MarkNotPregnant(c.Request.Context(), auth.AdminID(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) cancel(c *gin.Context) {
	detail, err := h.service.Cancel(c.Request.Context(), auth.AdminID(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) adjustDueDate(c *gin.Context) {
	var req adjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	detail, err := h.service.AdjustDueDate(c.Request.Context(), auth.AdminID(c), c.Param("id"), AdjustInput{
		DueDate: req.DueDate,
		Reason:  req.Reason,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func writeError(c *gin.Context, err error) {
	var validation *ValidationError
	switch {
	case errors.As(err, &validation):
		httpx.ValidationError(c, validation.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(c, http.StatusNotFound, "not_found", "繁殖记录不存在")
	case errors.Is(err, ErrConflict):
		httpx.Error(c, http.StatusConflict, "conflict", "当前繁殖状态不允许该操作")
	default:
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "服务器处理失败")
	}
}
