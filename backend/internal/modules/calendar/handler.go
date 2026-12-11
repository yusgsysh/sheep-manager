package calendar

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes the calendar endpoint.
type Handler struct {
	service *Service
}

// NewHandler builds the calendar handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts calendar routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/calendar", h.month)
}

func (h *Handler) month(c *gin.Context) {
	out, err := h.service.Month(c.Request.Context(), c.Query("month"))
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			httpx.ValidationError(c, validation.Fields)
			return
		}
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取日历失败")
		return
	}
	c.JSON(http.StatusOK, out)
}
