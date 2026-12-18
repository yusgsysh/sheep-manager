package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func embeddedTestApp(dist fstest.MapFS) *App {
	gin.SetMode(gin.TestMode)
	application := &App{cfg: config.Config{Mode: config.ModeAll}, engine: gin.New()}
	application.serveFrontendFS(dist)
	return application
}

func TestEmbeddedFrontendServesIndexAndAssets(t *testing.T) {
	application := embeddedTestApp(fstest.MapFS{
		"index.html":    {Data: []byte("<title>Sheep Manager</title>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	})

	for _, path := range []string{"/", "/sheep/123"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		application.Engine().ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "Sheep Manager") {
			t.Fatalf("%s = %d %q", path, recorder.Code, recorder.Body.String())
		}
		if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Fatalf("%s Content-Type = %q", path, got)
		}
	}

	recorder := httptest.NewRecorder()
	application.Engine().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "console.log(1)" {
		t.Fatalf("asset = %d %q", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}

	recorder = httptest.NewRecorder()
	application.Engine().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil))
	if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), "not_found") {
		t.Fatalf("API missing = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestEmbeddedFrontendMissingIndexReportsNotBuilt(t *testing.T) {
	application := embeddedTestApp(fstest.MapFS{".gitkeep": {Data: []byte{}}})
	recorder := httptest.NewRecorder()
	application.Engine().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), "前端尚未构建") {
		t.Fatalf("missing index = %d %q", recorder.Code, recorder.Body.String())
	}
}
