// Package app wires configuration, database, services and HTTP routes.
package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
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
	"github.com/yusgsysh/sheep-manager/backend/internal/webui"
)

// App owns the long-lived server dependencies.
type App struct {
	cfg            config.Config
	client         *ent.Client
	db             *sql.DB
	engine         *gin.Engine
	offlineAdminID string
}

// New opens the database, bootstraps the administrator and builds the router.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	if err := cfg.ValidateOffline(); err != nil {
		return nil, err
	}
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
	} else if !cfg.OfflineMode {
		if count, err := client.AdminUser.Query().Count(ctx); err == nil && count == 0 {
			slog.Warn("administrator account is not initialized; open the app to create it")
		}
	}
	offlineAdminID := ""
	if cfg.OfflineMode {
		offlineAdminID, err = auth.EnsureOfflineAdmin(ctx, client)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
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

	a := &App{cfg: cfg, client: client, db: db, engine: engine, offlineAdminID: offlineAdminID}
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
	if a.cfg.Mode != config.ModeAll {
		a.engine.NoRoute(noRouteHandler)
		return
	}
	if strings.TrimSpace(a.cfg.FrontendDir) != "" {
		a.serveFrontendDir(a.cfg.FrontendDir)
		return
	}
	dist, err := webui.FS()
	if err != nil {
		slog.Error("open embedded frontend", "error", err)
		a.engine.NoRoute(noRouteHandler)
		return
	}
	a.serveFrontendFS(dist)
}

func noRouteHandler(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		httpx.Error(c, http.StatusNotFound, "not_found", "接口不存在")
		return
	}
	httpx.Error(c, http.StatusNotFound, "not_found", "页面不存在")
}

func (a *App) serveFrontendDir(dir string) {
	root, err := filepath.Abs(dir)
	if err != nil {
		slog.Error("invalid FRONTEND_DIR", "error", err)
		a.engine.NoRoute(noRouteHandler)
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

func (a *App) serveFrontendFS(dist fs.FS) {
	a.engine.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			httpx.Error(c, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		clean := path.Clean("/" + c.Request.URL.Path)
		name := strings.TrimPrefix(clean, "/")
		if name == "" {
			name = "index.html"
		}
		if name != "index.html" {
			if data, err := fs.ReadFile(dist, name); err == nil {
				if strings.HasPrefix(clean, "/assets/") {
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				serveEmbeddedFile(c, name, data)
				return
			}
		}
		data, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			httpx.Error(c, http.StatusNotFound, "not_found", "前端尚未构建")
			return
		}
		serveEmbeddedFile(c, "index.html", data)
	})
}

func serveEmbeddedFile(c *gin.Context, name string, data []byte) {
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	c.Header("Content-Type", contentType)
	http.ServeContent(c.Writer, c.Request, name, time.Time{}, bytes.NewReader(data))
}

// Server is a bound HTTP server with its actual listening address.
type Server struct {
	ln    net.Listener
	srv   *http.Server
	errCh chan error
}

// Start binds the configured address and begins serving in the background.
func (a *App) Start() (*Server, error) {
	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("http server: %w", err)
	}
	srv := &http.Server{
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
	server := &Server{ln: ln, srv: srv, errCh: make(chan error, 1)}
	slog.Info("sheep-manager listening", "addr", ln.Addr().String(), "mode", a.cfg.Mode, "env", a.cfg.Env)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			server.errCh <- err
		}
	}()
	return server, nil
}

// URL returns the base URL of the bound listener.
func (s *Server) URL() string {
	return "http://" + s.ln.Addr().String()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

// Wait serves until ctx is canceled or the listener fails.
func (s *Server) Wait(ctx context.Context) error {
	select {
	case err := <-s.errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// Run starts the HTTP server and shuts down gracefully on ctx cancellation.
func (a *App) Run(ctx context.Context) error {
	server, err := a.Start()
	if err != nil {
		return err
	}
	return server.Wait(ctx)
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
