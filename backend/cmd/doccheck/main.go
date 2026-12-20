// Command doccheck keeps agent-facing documentation inside a fixed budget.
// It runs in CI; the rules live here instead of in a prose style guide.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	maxAgentsBytes = 4096
	maxReadmeBytes = 12000
	maxDesignBytes = 20000
	maxReportBytes = 20000
	maxTotalBytes  = 60000
)

var (
	allowedDocs      = map[string]bool{"AGENTS.md": true, "README.md": true, "DESIGN.md": true, "UI_UX_UPGRADE_REPORT.md": true}
	unresolvedMarker = regexp.MustCompile(`(?i)\b(TODO|TBD|FIXME)\b`)
	markdownLink     = regexp.MustCompile(`\]\(([^)]+)\)`)
)

func main() {
	root, err := repoRoot()
	if err != nil {
		fail(err)
	}
	if err := check(root); err != nil {
		fail(err)
	}
	fmt.Fprintf(os.Stderr, "doccheck: %d B of %d B budget used\n", totalBytes(root), maxTotalBytes)
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("repository root not found")
		}
		dir = parent
	}
}

func check(root string) error {
	var problems []string
	total := 0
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
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		base := entry.Name()

		if base == "AGENTS.md" && slash != "AGENTS.md" {
			problems = append(problems, fmt.Sprintf("%s: only the root AGENTS.md is allowed", slash))
		}
		if base == "CLAUDE.md" || base == "SKILL.md" || base == ".cursorrules" {
			problems = append(problems, fmt.Sprintf("%s: unstructured agent instructions are not allowed", slash))
		}
		if strings.HasPrefix(slash, ".cursor/") || strings.HasPrefix(slash, ".opencode/") {
			problems = append(problems, fmt.Sprintf("%s: agent-specific instruction files are not allowed", slash))
		}

		if !strings.HasSuffix(base, ".md") {
			return nil
		}
		if !allowedDocs[slash] {
			problems = append(problems, fmt.Sprintf("%s: markdown is not on the allowlist", slash))
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		total += len(body)
		if marker := unresolvedMarker.Find(body); marker != nil {
			problems = append(problems, fmt.Sprintf("%s: unresolved marker %q", slash, marker))
		}
		for _, link := range markdownLink.FindAllStringSubmatch(string(body), -1) {
			target := strings.TrimSpace(link[1])
			if target == "" || strings.HasPrefix(target, "#") || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			target = strings.SplitN(target, "#", 2)[0]
			if target == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), filepath.FromSlash(target))); err != nil {
				problems = append(problems, fmt.Sprintf("%s: broken link %q", slash, target))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	agents, err := fileBytes(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return err
	}
	readme, err := fileBytes(filepath.Join(root, "README.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if agents > maxAgentsBytes {
		problems = append(problems, fmt.Sprintf("AGENTS.md is %d bytes, budget is %d", agents, maxAgentsBytes))
	}
	if readme > maxReadmeBytes {
		problems = append(problems, fmt.Sprintf("README.md is %d bytes, budget is %d", readme, maxReadmeBytes))
	}
	design, err := fileBytes(filepath.Join(root, "DESIGN.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if design > maxDesignBytes {
		problems = append(problems, fmt.Sprintf("DESIGN.md is %d bytes, budget is %d", design, maxDesignBytes))
	}
	report, err := fileBytes(filepath.Join(root, "UI_UX_UPGRADE_REPORT.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if report > maxReportBytes {
		problems = append(problems, fmt.Sprintf("UI_UX_UPGRADE_REPORT.md is %d bytes, budget is %d", report, maxReportBytes))
	}
	if total > maxTotalBytes {
		problems = append(problems, fmt.Sprintf("agent-facing docs total %d bytes, budget is %d", total, maxTotalBytes))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return nil
}

func totalBytes(root string) int {
	total := 0
	for name := range allowedDocs {
		if n, err := fileBytes(filepath.Join(root, name)); err == nil {
			total += n
		}
	}
	return total
}

func fileBytes(path string) (int, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return len(body), nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "doccheck:", err)
	os.Exit(1)
}
