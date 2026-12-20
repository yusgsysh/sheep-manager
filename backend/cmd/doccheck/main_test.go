package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
}

func newRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "# Notes\n\nShort.\n")
	writeFile(t, root, "README.md", "# Readme\n\nShort.\n")
	return root
}

func TestCheckAcceptsBoundedDocs(t *testing.T) {
	if err := check(newRoot(t)); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRejectsExtraMarkdown(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "doc/design/spec.md", "# Spec\n")
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "not on the allowlist") {
		t.Fatalf("check = %v", err)
	}
}

func TestCheckRejectsBrokenLink(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "README.md", "# Readme\n\n[missing](missing.md)\n")
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "broken link") {
		t.Fatalf("check = %v", err)
	}
}

func TestCheckRejectsUnresolvedMarker(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "AGENTS.md", "# Notes\n\nTODO: finish this\n")
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "unresolved marker") {
		t.Fatalf("check = %v", err)
	}
}

func TestCheckRejectsNestedAgentsFile(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "backend/AGENTS.md", "# Nested\n")
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "only the root AGENTS.md") {
		t.Fatalf("check = %v", err)
	}
}

func TestCheckRejectsOversizedRootDocs(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "AGENTS.md", strings.Repeat("x", maxAgentsBytes+1))
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "AGENTS.md is") {
		t.Fatalf("check = %v", err)
	}
}

func TestCheckAcceptsAgentsOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "# Notes\n\nShort.\n")
	if err := check(root); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAcceptsRootDesignDocs(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "DESIGN.md", "# Design\n")
	writeFile(t, root, "UI_UX_UPGRADE_REPORT.md", "# Report\n")
	if err := check(root); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRejectsOversizedDesignDoc(t *testing.T) {
	root := newRoot(t)
	writeFile(t, root, "DESIGN.md", strings.Repeat("x", maxDesignBytes+1))
	err := check(root)
	if err == nil || !strings.Contains(err.Error(), "DESIGN.md is") {
		t.Fatalf("check = %v", err)
	}
}
