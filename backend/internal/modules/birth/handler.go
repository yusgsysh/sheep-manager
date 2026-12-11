package birth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes production endpoints.
type Handler struct {
	service *Service
}

// NewHandler builds the birth handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register mounts birth routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/births", h.list)
	group.POST("/births", h.create)
	group.GET("/births/:id", h.get)
	group.POST("/births/:id/lambs/:lambId/profile", h.createProfile)
}

type lambRequest struct {
	Sex           string `json:"sex"`
	Outcome       string `json:"outcome"`
	CreateProfile bool   `json:"create_profile"`
	Name          string `json:"name"`
	Notes         string `json:"notes"`
}

type createRequest struct {
	BreedingRecordID string        `json:"breeding_record_id"`
	ActualBirthDate  string        `json:"actual_birth_date"`
	Notes            string        `json:"notes"`
	Lambs            []lambRequest `json:"lambs"`
}

type profileRequest struct {
	Name  string `json:"name"`
	Notes string `json:"notes"`
}

func (h *Handler) list(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 50, 200)
	offset := httpx.Offset(c.Query("offset"))
	items, total, err := h.service.List(c.Request.Context(), ListParams{
		SheepID: c.Query("sheep_id"),
		From:    c.Query("from"),
		To:      c.Query("to"),
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.BirthSummary]{Items: items, Total: total, Limit: limit, Offset: offset})
}

func (h *Handler) get(c *gin.Context) {
	detail, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	lambs := make([]LambInput, 0, len(req.Lambs))
	for _, lamb := range req.Lambs {
		lambs = append(lambs, LambInput{
			Sex:           lamb.Sex,
			Outcome:       lamb.Outcome,
			CreateProfile: lamb.CreateProfile,
			Name:          lamb.Name,
			Notes:         lamb.Notes,
		})
	}
	detail, err := h.service.Create(c.Request.Context(), auth.AdminID(c), CreateInput{
		BreedingRecordID: req.BreedingRecordID,
		ActualBirthDate:  req.ActualBirthDate,
		Notes:            req.Notes,
		Lambs:            lambs,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func (h *Handler) createProfile(c *gin.Context) {
	var req profileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	detail, err := h.service.CreateProfile(c.Request.Context(), auth.AdminID(c), c.Param("id"), c.Param("lambId"), ProfileInput{
		Name:  req.Name,
		Notes: req.Notes,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func writeError(c *gin.Context, err error) {
	var validation *ValidationError
	switch {
	case errors.As(err, &validation):
		httpx.ValidationError(c, validation.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(c, http.StatusNotFound, "not_found", "记录不存在")
	case errors.Is(err, ErrConflict):
		httpx.Error(c, http.StatusConflict, "conflict", "该配种记录已登记生产，或当前状态不允许登记生产")
	default:
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "服务器处理失败")
	}
}
