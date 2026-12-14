package sheep

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
	economicsmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/economics"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
)

// Handler exposes the sheep and photo endpoints.
type Handler struct {
	service   *Service
	photos    *PhotoService
	maxUpload int64
}

// NewHandler builds the sheep handler.
func NewHandler(service *Service, photos *PhotoService, maxUpload int64) *Handler {
	return &Handler{service: service, photos: photos, maxUpload: maxUpload}
}

// Register mounts sheep and photo routes on the protected group.
func (h *Handler) Register(group *gin.RouterGroup) {
	group.GET("/sheep", h.list)
	group.POST("/sheep", h.create)
	group.GET("/sheep/:id", h.get)
	group.PATCH("/sheep/:id", h.update)
	group.POST("/sheep/:id/status", h.changeStatus)

	group.GET("/sheep/:id/photos", h.listPhotos)
	group.POST("/sheep/:id/photos", h.uploadPhoto)
	group.POST("/sheep/:id/photos/:photoId/current", h.setCurrentPhoto)
	group.DELETE("/sheep/:id/photos/:photoId", h.deletePhoto)
	group.GET("/photos/:id", h.photo)
	group.GET("/photos/:id/thumbnail", h.thumbnail)
}

type createRequest struct {
	Name               string  `json:"name"`
	Sex                string  `json:"sex"`
	BirthDate          *string `json:"birth_date"`
	Notes              string  `json:"notes"`
	Breed              string  `json:"breed"`
	FlockID            *string `json:"flock_id"`
	BatchID            *string `json:"batch_id"`
	BirthWeightGrams   *int    `json:"birth_weight_grams"`
	CurrentWeightGrams *int    `json:"current_weight_grams"`
}

type statusRequest struct {
	Status        string `json:"status"`
	ChangedDate   string `json:"changed_date"`
	Notes         string `json:"notes"`
	Force         bool   `json:"force"`
	SalePrice     string `json:"sale_price"`
	SaleWeightJin string `json:"sale_weight_jin"`
	SaleWeight    string `json:"sale_weight"`
}

func (h *Handler) list(c *gin.Context) {
	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Status: c.Query("status"),
		Sex:    c.Query("sex"),
		Query:  c.Query("q"),
		Sort:   c.Query("sort"),
		Limit:  httpx.Limit(c.Query("limit"), 50, 200),
		Offset: httpx.Offset(c.Query("offset")),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Page[api.Sheep]{
		Items:  items,
		Total:  total,
		Limit:  httpx.Limit(c.Query("limit"), 50, 200),
		Offset: httpx.Offset(c.Query("offset")),
	})
}

func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	detail, err := h.service.Create(c.Request.Context(), auth.AdminID(c), CreateInput(req))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func (h *Handler) get(c *gin.Context) {
	detail, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) update(c *gin.Context) {
	var req UpdateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	detail, err := h.service.Update(c.Request.Context(), auth.AdminID(c), c.Param("id"), req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) changeStatus(c *gin.Context) {
	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	saleWeightJin := req.SaleWeightJin
	if saleWeightJin == "" {
		saleWeightJin = req.SaleWeight
	}
	detail, err := h.service.ChangeStatus(c.Request.Context(), auth.AdminID(c), c.Param("id"), StatusInput{
		Status:        req.Status,
		ChangedDate:   req.ChangedDate,
		Notes:         req.Notes,
		Force:         req.Force,
		SalePrice:     req.SalePrice,
		SaleWeightJin: saleWeightJin,
	})
	if blocking, ok := errors.AsType[*ActiveBreedingError](err); ok {
		httpx.ErrorWithDetails(c, http.StatusConflict, "active_breeding_records", "该羊只仍有未完成的配种记录，请确认后再变更状态", gin.H{
			"records": blocking.Records,
		})
		return
	}
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) listPhotos(c *gin.Context) {
	photos, err := h.photos.List(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": photos})
}

func (h *Handler) uploadPhoto(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUpload+(1<<20))
	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请选择要上传的照片")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, h.maxUpload+1))
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "读取照片失败")
		return
	}
	if int64(len(data)) > h.maxUpload {
		httpx.Error(c, http.StatusRequestEntityTooLarge, "file_too_large", "照片超过大小限制")
		return
	}
	photo, err := h.photos.Upload(c.Request.Context(), auth.AdminID(c), c.Param("id"), header.Filename, data)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, photo)
}

func (h *Handler) setCurrentPhoto(c *gin.Context) {
	if err := h.photos.SetCurrent(c.Request.Context(), auth.AdminID(c), c.Param("id"), c.Param("photoId")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) deletePhoto(c *gin.Context) {
	if err := h.photos.Delete(c.Request.Context(), auth.AdminID(c), c.Param("id"), c.Param("photoId")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) photo(c *gin.Context) {
	file, photo, err := h.photos.Open(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", thumbnailCacheControl)
	c.Header("Content-Disposition", "inline")
	c.DataFromReader(http.StatusOK, photo.FileSize, photo.MimeType, file, nil)
}

func (h *Handler) thumbnail(c *gin.Context) {
	file, mimeType, size, cacheControl, err := h.photos.OpenThumbnailWithCache(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", cacheControl)
	c.Header("Content-Disposition", "inline")
	c.DataFromReader(http.StatusOK, size, mimeType, file, nil)
}

func writeError(c *gin.Context, err error) {
	var validation *ValidationError
	switch {
	case errors.As(err, &validation):
		httpx.ValidationError(c, validation.Fields)
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrPhotoNotFound):
		httpx.Error(c, http.StatusNotFound, "not_found", "记录不存在")
	case errors.Is(err, ErrInvalidImage):
		httpx.Error(c, http.StatusUnsupportedMediaType, "invalid_image", "仅支持 JPG、HEIC、PNG、WebP、GIF、BMP 或 TIFF 图片")
	case errors.Is(err, ErrConflict):
		httpx.Error(c, http.StatusConflict, "conflict", "当前状态不允许该操作")
	case errors.Is(err, economicsmodule.ErrPeriodClosed):
		httpx.Error(c, http.StatusConflict, "period_closed", "该会计期间已关账，不能修改或新增记录")
	case errors.Is(err, storage.ErrInvalidKey):
		httpx.Error(c, http.StatusBadRequest, "bad_request", "无效的照片路径")
	default:
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "服务器处理失败")
	}
}
