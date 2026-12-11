package audit

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes the audit log list.
type Handler struct {
	service *Service
}

// NewHandler builds the audit handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts audit routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/audit-logs", h.list)
}

func (h *Handler) list(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 50, 200)
	offset := httpx.Offset(c.Query("offset"))
	items, total, err := h.service.List(c.Request.Context(), c.Query("entity_type"), c.Query("entity_id"), limit, offset)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取操作记录失败")
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.AuditLog]{Items: items, Total: total, Limit: limit, Offset: offset})
}
