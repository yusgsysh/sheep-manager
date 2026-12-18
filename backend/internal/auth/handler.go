package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

// Handler exposes the authentication endpoints.
type Handler struct {
	service *Service
	cfg     config.Config
}

// NewHandler builds the auth HTTP handler.
func NewHandler(service *Service, cfg config.Config) *Handler {
	return &Handler{service: service, cfg: cfg}
}

// Register mounts the public and protected auth routes.
func (h *Handler) Register(public, protected *gin.RouterGroup) {
	public.GET("/auth/setup", h.setupStatus)
	public.POST("/auth/setup", h.setup)
	public.POST("/auth/login", h.login)
	public.POST("/auth/refresh", h.refresh)
	public.POST("/auth/logout", h.logout)
	protected.GET("/auth/me", h.me)
	protected.GET("/auth/sessions", h.sessions)
	protected.DELETE("/auth/sessions/:id", h.revokeSession)
}

type setupRequest struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (h *Handler) setupStatus(c *gin.Context) {
	required, err := h.service.SetupStatus(c.Request.Context())
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取初始化状态失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"required": required, "offline": h.cfg.OfflineMode})
}

func (h *Handler) offlineDisabled(c *gin.Context) bool {
	if !h.cfg.OfflineMode {
		return false
	}
	httpx.Error(c, http.StatusForbidden, "offline_mode", "离线模式无需登录")
	return true
}

func (h *Handler) setup(c *gin.Context) {
	if h.offlineDisabled(c) {
		return
	}
	var req setupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	tokens, err := h.service.Setup(
		c.Request.Context(),
		req.Username,
		req.Password,
		req.DeviceName,
		c.Request.UserAgent(),
		c.ClientIP(),
	)
	if err != nil {
		var validation *SetupValidationError
		switch {
		case errors.As(err, &validation):
			httpx.ValidationError(c, validation.Fields)
		case errors.Is(err, ErrAlreadyInitialized):
			httpx.Error(c, http.StatusConflict, "already_initialized", "管理员账号已创建，请直接登录")
		case errors.Is(err, ErrRateLimited):
			httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "初始化请求过于频繁，请稍后再试")
		default:
			httpx.Error(c, http.StatusInternalServerError, "internal_error", "初始化失败")
		}
		return
	}
	h.setRefreshCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusCreated, h.toResponse(tokens))
}

type loginRequest struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	DeviceName string `json:"device_name"`
}

type tokensResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int       `json:"expires_in"`
	User        User      `json:"user"`
	Session     Session   `json:"session"`
	ServerTime  time.Time `json:"server_time"`
}

func (h *Handler) login(c *gin.Context) {
	if h.offlineDisabled(c) {
		return
	}
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "bad_request", "请求格式不正确")
		return
	}
	tokens, err := h.service.Login(c.Request.Context(), strings.TrimSpace(req.Username), req.Password, req.DeviceName, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httpx.Error(c, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		case errors.Is(err, ErrRateLimited):
			httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "登录尝试过于频繁，请稍后再试")
		default:
			httpx.Error(c, http.StatusInternalServerError, "internal_error", "登录失败")
		}
		return
	}
	h.setRefreshCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusOK, h.toResponse(tokens))
}

func (h *Handler) refresh(c *gin.Context) {
	if h.offlineDisabled(c) {
		return
	}
	raw, err := c.Cookie(RefreshCookieName)
	if err != nil || raw == "" {
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "登录状态已失效，请重新登录")
		return
	}
	tokens, err := h.service.Refresh(c.Request.Context(), raw)
	if err != nil {
		h.clearRefreshCookie(c)
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "登录状态已失效，请重新登录")
		return
	}
	h.setRefreshCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusOK, h.toResponse(tokens))
}

func (h *Handler) logout(c *gin.Context) {
	if h.offlineDisabled(c) {
		return
	}
	raw, _ := c.Cookie(RefreshCookieName)
	if raw != "" {
		_ = h.service.Logout(c.Request.Context(), raw)
	}
	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), AdminID(c))
	if err != nil {
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "账号不可用")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) sessions(c *gin.Context) {
	sessions, err := h.service.Sessions(c.Request.Context(), AdminID(c), SessionID(c))
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "internal_error", "读取登录设备失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": sessions})
}

func (h *Handler) revokeSession(c *gin.Context) {
	if err := h.service.RevokeSession(c.Request.Context(), AdminID(c), c.Param("id")); err != nil {
		httpx.Error(c, http.StatusNotFound, "not_found", "登录设备不存在")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) toResponse(tokens Tokens) tokensResponse {
	return tokensResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   tokens.TokenType,
		ExpiresIn:   tokens.ExpiresIn,
		User:        tokens.User,
		Session:     tokens.Session,
		ServerTime:  time.Now().UTC(),
	}
}

func (h *Handler) setRefreshCookie(c *gin.Context, raw string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(RefreshCookieName, raw, int(h.cfg.RefreshTokenTTL.Seconds()), RefreshCookiePath, "", h.cfg.SecureCookies, true)
}

func (h *Handler) clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(RefreshCookieName, "", -1, RefreshCookiePath, "", h.cfg.SecureCookies, true)
}
