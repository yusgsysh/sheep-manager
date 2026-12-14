// Package app wires configuration, database, services and HTTP routes.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
	auditmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/audit"
	birthmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	breedingmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/breeding"
	calendarmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/calendar"
	dashboardmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/dashboard"
	economicsmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/economics"
	settingsmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	sheepmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
)

// App owns the long-lived server dependencies.
type App struct {
	cfg    config.Config
	client *ent.Client
	db     *sql.DB
	engine *gin.Engine
}

// New opens the database, bootstraps the administrator and builds the router.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	client, db, err := database.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if cfg.AdminPassword != "" {
		if err := auth.EnsureAdmin(ctx, client, cfg.AdminUsername, cfg.AdminPassword); err != nil {
			_ = db.Close()
			return nil, err
		}
	} else if count, err := client.AdminUser.Query().Count(ctx); err == nil && count == 0 {
		slog.Warn("administrator account is not initialized; open the app to create it")
	}

	settingsService, err := settingsmodule.New(ctx, client, cfg)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	store, err := storage.NewLocal(cfg.StoragePath)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	economicsService, err := economicsmodule.NewService(ctx, client, settingsService)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	photoService := sheepmodule.NewPhotoService(client, store, cfg.MaxUploadBytes)
	sheepService := sheepmodule.NewService(client, settingsService, photoService)
	authService := auth.NewService(client, cfg)

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), securityHeaders(), cors(cfg.CORSOrigins), limitRequestBody())
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}

	a := &App{cfg: cfg, client: client, db: db, engine: engine}
	a.routes(
		auth.NewHandler(authService, cfg),
		sheepmodule.NewHandler(sheepService, photoService, cfg.MaxUploadBytes),
		breedingmodule.NewHandler(breedingmodule.NewService(client, settingsService)),
		birthmodule.NewHandler(birthmodule.NewService(client, settingsService)),
		dashboardmodule.NewHandler(dashboardmodule.NewService(client, settingsService)),
		calendarmodule.NewHandler(calendarmodule.NewService(client, settingsService)),
		settingsmodule.NewHandler(settingsService),
		auditmodule.NewHandler(auditmodule.NewService(client)),
		economicsmodule.NewHandler(economicsService),
	)
	a.serveFrontend()
	return a, nil
}

// Engine exposes the HTTP handler (used by tests).
func (a *App) Engine() *gin.Engine { return a.engine }

// Close releases the database handle.
func (a *App) Close() error {
	if a.client != nil {
		return a.client.Close()
	}
	if a.db != nil {
		return a.db.Close()
	}
	return nil
}

func (a *App) serveFrontend() {
	if a.cfg.Mode != config.ModeAll || strings.TrimSpace(a.cfg.FrontendDir) == "" {
		a.engine.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				httpx.Error(c, http.StatusNotFound, "not_found", "接口不存在")
				return
			}
			httpx.Error(c, http.StatusNotFound, "not_found", "页面不存在")
		})
		return
	}
	root, err := filepath.Abs(a.cfg.FrontendDir)
	if err != nil {
		slog.Error("invalid FRONTEND_DIR", "error", err)
		return
	}
	index := filepath.Join(root, "index.html")
	a.engine.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			httpx.Error(c, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		clean := filepath.Clean("/" + c.Request.URL.Path)
		file := filepath.Join(root, filepath.FromSlash(clean))
		if !strings.HasPrefix(file, root+string(os.PathSeparator)) && file != root {
			httpx.Error(c, http.StatusNotFound, "not_found", "页面不存在")
			return
		}
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			if strings.HasPrefix(clean, "/assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			c.File(file)
			return
		}
		if _, err := os.Stat(index); err != nil {
			httpx.Error(c, http.StatusNotFound, "not_found", "前端尚未构建")
			return
		}
		c.File(index)
	})
}

// Run starts the HTTP server and shuts down gracefully on ctx cancellation.
func (a *App) Run(ctx context.Context) error {
	addr := a.cfg.Host + ":" + a.cfg.Port
	server := &http.Server{
		Addr:    addr,
		Handler: a.engine,
		// A photo upload over a slow mobile connection can take far longer than
		// the request itself: the deadline covers reading the body, decoding
		// HEIC, scaling and encoding the thumbnail, and writing the response.
		// Timeouts must leave room for that whole flow, otherwise the server
		// drops the connection after committing the upload and the client
		// reports a failure for a photo that was actually stored.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("sheep-manager listening", "addr", addr, "mode", a.cfg.Mode, "env", a.cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

const maxJSONBodyBytes = 1 << 20

// limitRequestBody bounds every non-multipart request body before Gin or a
// handler starts decoding it. Photo uploads use their own, larger limit.
func limitRequestBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		contentType := strings.ToLower(c.GetHeader("Content-Type"))
		if strings.HasPrefix(contentType, "multipart/form-data") &&
			c.Request.Method == http.MethodPost &&
			strings.HasPrefix(c.Request.URL.Path, "/api/v1/sheep/") &&
			strings.HasSuffix(c.Request.URL.Path, "/photos") {
			c.Next()
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBodyBytes)
		c.Next()
	}
}

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'")
		c.Next()
	}
}

func cors(origins []string) gin.HandlerFunc {
	if len(origins) == 0 {
		return func(c *gin.Context) { c.Next() }
	}
	allowed := map[string]bool{}
	for _, origin := range origins {
		allowed[origin] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if allowed[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
			c.Header("Access-Control-Expose-Headers", "Idempotent-Replayed, Retry-After, X-Overdue-Total, X-Overdue-Limit, X-Overdue-Offset")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
		}
		c.Next()
	}
}
