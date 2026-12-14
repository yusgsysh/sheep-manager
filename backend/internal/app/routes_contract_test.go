package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

// Every API path is listed here on purpose. The README used to duplicate this
// list as prose; this test is the executable contract instead.
var apiRouteContract = []string{
	"DELETE /api/v1/auth/sessions/:id",
	"DELETE /api/v1/sheep/:id/photos/:photoId",
	"GET /api/v1/audit-logs",
	"GET /api/v1/auth/me",
	"GET /api/v1/auth/sessions",
	"GET /api/v1/auth/setup",
	"GET /api/v1/births",
	"GET /api/v1/births/:id",
	"GET /api/v1/breeding",
	"GET /api/v1/breeding/:id",
	"GET /api/v1/calendar",
	"GET /api/v1/dashboard/reminders",
	"GET /api/v1/dashboard/summary",
	"GET /api/v1/economics/batches",
	"GET /api/v1/economics/categories",
	"GET /api/v1/economics/dashboard",
	"GET /api/v1/economics/export/transactions",
	"GET /api/v1/economics/flocks",
	"GET /api/v1/economics/periods",
	"GET /api/v1/economics/sheep/:id",
	"GET /api/v1/economics/transactions",
	"GET /api/v1/economics/transactions/:id",
	"GET /api/v1/economics/valuations",
	"PATCH /api/v1/economics/batches/:id",
	"PATCH /api/v1/economics/flocks/:id",
	"PATCH /api/v1/economics/transactions/:id",
	"POST /api/v1/economics/batches",
	"POST /api/v1/economics/cost-categories",
	"POST /api/v1/economics/flocks",
	"POST /api/v1/economics/import/transactions",
	"POST /api/v1/economics/periods/:id/reopen",
	"POST /api/v1/economics/periods/close",
	"POST /api/v1/economics/revenue-categories",
	"POST /api/v1/economics/transactions",
	"POST /api/v1/economics/transactions/:id/cancel",
	"POST /api/v1/economics/transactions/:id/reverse",
	"POST /api/v1/economics/valuations",
	"GET /api/v1/photos/:id",
	"GET /api/v1/photos/:id/thumbnail",
	"GET /api/v1/settings",
	"GET /api/v1/sheep",
	"GET /api/v1/sheep/:id",
	"GET /api/v1/sheep/:id/photos",
	"GET /healthz",
	"PATCH /api/v1/breeding/:id/due-date",
	"PATCH /api/v1/sheep/:id",
	"POST /api/v1/auth/login",
	"POST /api/v1/auth/logout",
	"POST /api/v1/auth/refresh",
	"POST /api/v1/auth/setup",
	"POST /api/v1/births",
	"POST /api/v1/births/:id/lambs/:lambId/profile",
	"POST /api/v1/breeding",
	"POST /api/v1/breeding/:id/cancel",
	"POST /api/v1/breeding/:id/confirm",
	"POST /api/v1/breeding/:id/not-pregnant",
	"POST /api/v1/sheep",
	"POST /api/v1/sheep/:id/photos",
	"POST /api/v1/sheep/:id/photos/:photoId/current",
	"POST /api/v1/sheep/:id/status",
	"PUT /api/v1/settings",
}

var publicRoutes = map[string]bool{
	"GET /healthz":              true,
	"GET /api/v1/auth/setup":    true,
	"POST /api/v1/auth/setup":   true,
	"POST /api/v1/auth/login":   true,
	"POST /api/v1/auth/refresh": true,
	"POST /api/v1/auth/logout":  true,
}

func contractApp(t *testing.T) *app.App {
	t.Helper()
	dir := t.TempDir()
	application, err := app.New(context.Background(), config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "routes.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-routes-contract-secret-0123456789",
		AdminUsername:   "admin",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(func() { _ = application.Close() })
	return application
}

func registeredRoutes(application *app.App) []string {
	routes := application.Engine().Routes()
	out := make([]string, 0, len(routes))
	for _, route := range routes {
		out = append(out, route.Method+" "+route.Path)
	}
	sort.Strings(out)
	return out
}

func TestAPIRouteContract(t *testing.T) {
	got := registeredRoutes(contractApp(t))
	want := slices.Clone(apiRouteContract)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("route contract drifted:\n got: %v\nwant: %v\nUpdate apiRouteContract deliberately when a route changes.", got, want)
	}
}

func TestNonPublicRoutesRejectAnonymousRequests(t *testing.T) {
	application := contractApp(t)
	server := httptest.NewServer(application.Engine())
	t.Cleanup(server.Close)

	for _, route := range registeredRoutes(application) {
		if publicRoutes[route] {
			continue
		}
		method, path, ok := strings.Cut(route, " ")
		if !ok {
			t.Fatalf("bad route %q", route)
		}
		url := server.URL + concretePath(path)
		req, err := http.NewRequest(method, url, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s without a token = %d, want 401", method, path, resp.StatusCode)
		}
	}
}

func concretePath(path string) string {
	const id = "11111111-1111-1111-1111-111111111111"
	path = strings.ReplaceAll(path, ":photoId", id)
	path = strings.ReplaceAll(path, ":lambId", id)
	path = strings.ReplaceAll(path, ":id", id)
	return path
}
