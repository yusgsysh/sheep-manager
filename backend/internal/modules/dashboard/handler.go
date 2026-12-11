package dashboard

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes dashboard endpoints.
type Handler struct {
	service *Service
}

// NewHandler builds the dashboard handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts dashboard routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/dashboard/summary", h.summary)
	group.GET("/dashboard/reminders", h.reminders)
}

func (h *Handler) summary(c *gin.Context) {
	summary, err := h.service.Summary(c.Request.Context())
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取首页统计失败")
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) reminders(c *gin.Context) {
	limit := httpx.Limit(c.Query("overdue_limit"), defaultOverdueLimit, maxOverdueLimit)
	offset := httpx.Offset(c.Query("overdue_offset"))
	groups, total, err := h.service.RemindersPage(c.Request.Context(), limit, offset)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取预产提醒失败")
		return
	}
	// Keep the response body unchanged while exposing overdue pagination metadata.
	c.Header("X-Overdue-Total", strconv.Itoa(total))
	c.Header("X-Overdue-Limit", strconv.Itoa(limit))
	c.Header("X-Overdue-Offset", strconv.Itoa(offset))
	c.JSON(http.StatusOK, groups)
}
