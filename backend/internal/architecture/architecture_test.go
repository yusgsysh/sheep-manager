package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func goFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "dist", "data":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func imports(t *testing.T, path string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("unquote import in %s: %v", path, err)
		}
		out = append(out, value)
	}
	return out
}

func TestBackendLayeringIsEnforced(t *testing.T) {
	root := repoRoot(t)
	backend := filepath.Join(root, "backend")
	for _, path := range goFiles(t, backend) {
		rel, err := filepath.Rel(backend, path)
		if err != nil {
			t.Fatal(err)
		}
		slash := filepath.ToSlash(rel)

		// Generated ent code keeps its own structure; the rules below apply to
		// the code we maintain.
		if strings.HasPrefix(slash, "ent/") {
			continue
		}
		if strings.HasSuffix(slash, "_test.go") {
			continue
		}

		imported := imports(t, path)
		if strings.HasPrefix(slash, "internal/domain/") {
			for _, forbidden := range []string{"net/http", "database/sql", "github.com/gin-gonic/gin", "github.com/yusgsysh/sheep-manager/backend/ent", "github.com/yusgsysh/sheep-manager/backend/internal/modules"} {
				if containsImport(imported, forbidden) {
					t.Errorf("%s: domain must stay pure, found import %q", slash, forbidden)
				}
			}
		}
		if strings.HasPrefix(slash, "internal/modules/") && strings.HasSuffix(slash, "/handler.go") {
			for _, forbidden := range []string{"database/sql", "github.com/yusgsysh/sheep-manager/backend/ent"} {
				if containsImport(imported, forbidden) {
					t.Errorf("%s: handlers must call services, not %q", slash, forbidden)
				}
			}
		}
		if strings.HasPrefix(slash, "internal/modules/") && strings.HasSuffix(slash, "/service.go") {
			for _, forbidden := range []string{"net/http", "github.com/gin-gonic/gin"} {
				if containsImport(imported, forbidden) {
					t.Errorf("%s: services must not depend on HTTP, found %q", slash, forbidden)
				}
			}
		}
		if containsImport(imported, "database/sql") && !sqlAllowed(slash) {
			t.Errorf("%s: raw database access belongs in internal/database or internal/idempotency", slash)
		}
		for _, forbidden := range []string{
			"github.com/lib/pq",
			"github.com/jackc/pgx",
			"ariga.io/atlas",
			"github.com/aws/aws-sdk-go",
			"github.com/redis/go-redis",
		} {
			if containsImport(imported, forbidden) {
				t.Errorf("%s: %q is not part of the V1 architecture", slash, forbidden)
			}
		}
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(body), ".Schema.Create(") {
			t.Errorf("%s: schema changes must use the versioned migrations, not Schema.Create", slash)
		}
	}
}

func containsImport(imports []string, want string) bool {
	for _, imported := range imports {
		if imported == want || strings.HasPrefix(imported, want+"/") {
			return true
		}
	}
	return false
}

func sqlAllowed(path string) bool {
	return strings.HasPrefix(path, "internal/database/") ||
		strings.HasPrefix(path, "internal/idempotency/") ||
		strings.HasPrefix(path, "internal/app/") ||
		strings.HasPrefix(path, "internal/testutil/") ||
		strings.HasPrefix(path, "cmd/server/")
}

func TestGoModHasNoRejectedRuntimeDependencies(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "backend", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(body), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "// indirect") {
			continue
		}
		for _, module := range []string{"github.com/lib/pq", "github.com/jackc/pgx", "ariga.io/atlas", "github.com/aws/aws-sdk-go", "github.com/redis/go-redis"} {
			if strings.HasPrefix(trimmed, module+" ") {
				t.Errorf("go.mod directly requires %s, but V1 is SQLite + local storage only", module)
			}
		}
	}
}

func TestFrontendTransportStaysInOnePlace(t *testing.T) {
	root := repoRoot(t)
	src := filepath.Join(root, "frontend", "src")
	err := filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".ts") && !strings.HasSuffix(path, ".tsx") {
			return nil
		}
		if strings.HasSuffix(path, ".test.ts") || strings.HasSuffix(path, ".test.tsx") {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		if fetchCall.MatchString(text) && filepath.ToSlash(rel) != "lib/api/client.ts" {
			t.Errorf("%s: call the API client instead of fetch()", filepath.ToSlash(rel))
		}
		for _, forbidden := range []string{"sessionStorage", "dangerouslySetInnerHTML", "document.cookie"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s: %q is not allowed in the frontend", filepath.ToSlash(rel), forbidden)
			}
		}
		// Theme preference is non-sensitive UI-only data; no other frontend
		// module may persist to localStorage.
		if strings.Contains(text, "localStorage") && filepath.ToSlash(rel) != "lib/theme.ts" {
			t.Errorf("%s: %q is not allowed in the frontend", filepath.ToSlash(rel), "localStorage")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var fetchCall = regexp.MustCompile(`\bfetch\(`)
