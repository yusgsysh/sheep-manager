package settings

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes GET/PUT /settings.
type Handler struct {
	service *Service
}

// NewHandler builds the settings handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts the settings routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/settings", h.get)
	group.PUT("/settings", h.update)
}

func (h *Handler) get(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.Current().Settings)
}

func (h *Handler) update(c *gin.Context) {
	var in api.Settings
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	out, err := h.service.Update(c.Request.Context(), auth.AdminID(c), in)
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			httpx.ValidationError(c, validation.Fields)
			return
		}
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "保存设置失败")
		return
	}
	c.JSON(http.StatusOK, out)
}
