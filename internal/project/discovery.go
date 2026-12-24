package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func discover(root string) (Initialization, error) {
	result := Initialization{GitRoot: findGitRoot(root)}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrPermission) && path != root {
			// A database container, for example, keeps a private data directory here.
			return fs.SkipDir
		}
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		name := entry.Name()
		if entry.IsDir() {
			if skipDiscoveryDirectory(name) {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		lowerName := strings.ToLower(name)
		if strings.HasSuffix(lowerName, ".md") &&
			(lowerName == "spec.md" || lowerName == "requirements.md" || lowerName == "veritrellis.md" ||
				strings.HasPrefix(relative, "specs/") || strings.HasPrefix(relative, "openspec/specs/")) {
			result.Specifications = append(result.Specifications, relative)
		}
		if framework := testFramework(lowerName); framework != "" && !slices.Contains(result.Frameworks, framework) {
			result.Frameworks = append(result.Frameworks, framework)
		}
		return nil
	})
	slices.Sort(result.Frameworks)
	return result, err
}

func skipDiscoveryDirectory(name string) bool {
	switch name {
	case ".git", ".veritrellis", "node_modules", ".venv", "vendor", ".pnpm-store":
		return true
	default:
		return false
	}
}

func findGitRoot(root string) string {
	for dir := root; ; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil && (info.IsDir() || info.Mode().IsRegular()) {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}

func testFramework(name string) string {
	switch {
	case name == "pytest.ini", name == ".pytest.ini":
		return "pytest"
	case strings.HasPrefix(name, "jest.config."):
		return "Jest"
	case strings.HasPrefix(name, "vitest.config."):
		return "Vitest"
	case strings.HasPrefix(name, "playwright.config."):
		return "Playwright"
	case strings.HasSuffix(name, "_test.go"):
		return "Go testing"
	default:
		return ""
	}
}
