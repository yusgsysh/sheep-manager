package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/idempotency"
	auditmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/audit"
	birthmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/birth"
	breedingmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/breeding"
	calendarmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/calendar"
	dashboardmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/dashboard"
	economicsmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/economics"
	settingsmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
	sheepmodule "github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
)

// routes mounts every API route.
func (a *App) routes(
	authHandler *auth.Handler,
	sheepHandler *sheepmodule.Handler,
	breedingHandler *breedingmodule.Handler,
	birthHandler *birthmodule.Handler,
	dashboardHandler *dashboardmodule.Handler,
	calendarHandler *calendarmodule.Handler,
	settingsHandler *settingsmodule.Handler,
	auditHandler *auditmodule.Handler,
	economicsHandler *economicsmodule.Handler,
) {
	a.engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := a.engine.Group("/api/v1")
	public := api.Group("")
	protected := api.Group("")
	if a.cfg.OfflineMode {
		protected.Use(auth.RequireOffline(a.offlineAdminID))
	} else {
		protected.Use(auth.Require(a.cfg.TokenSecret, a.client))
	}
	protected.Use(idempotency.New(a.db).Middleware())

	authHandler.Register(public, protected)
	sheepHandler.Register(protected)
	breedingHandler.Register(protected)
	birthHandler.Register(protected)
	dashboardHandler.Register(protected)
	calendarHandler.Register(protected)
	settingsHandler.Register(protected)
	auditHandler.Register(protected)
	economicsHandler.Register(protected)
}
