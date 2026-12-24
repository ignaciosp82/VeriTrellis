package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"veritrellis/internal/requirements"
)

func ScanRequirements(root string) ([]requirements.Requirement, bool, error) {
	cfg, _, err := loadConfiguration(filepath.Join(root, ConfigFile), filepath.Base(root))
	if err != nil {
		return nil, false, err
	}
	items, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	return items, cfg.Paths.Importer == "" || cfg.Paths.Importer == "auto", err
}

func scanRequirements(root string, patterns []string, importer string) ([]requirements.Requirement, error) {
	var items []requirements.Requirement
	var err error
	automatic := importer == "" || importer == "auto"
	if automatic || importer == "openspec" && len(patterns) == 0 {
		items, err = scanOpenSpec(root)
		if err != nil || len(patterns) == 0 {
			return items, err
		}
	} else {
		switch importer {
		case "openspec", "markdown", "native", "spec-kit", "spec-kitty", "kiro", "bmad", "zeespec", "spectorque":
		default:
			return nil, fmt.Errorf("unknown paths.importer %q", importer)
		}
		if len(patterns) == 0 {
			return nil, fmt.Errorf("paths.importer %q requires paths.specifications", importer)
		}
	}
	globs := make([][]string, 0, len(patterns))
	for _, pattern := range patterns {
		if !filepath.IsLocal(pattern) || filepath.Clean(pattern) == "." {
			return nil, fmt.Errorf("specification pattern %q must be relative to the project", pattern)
		}
		segments := strings.Split(filepath.ToSlash(filepath.Clean(pattern)), "/")
		for _, segment := range segments {
			if _, err := path.Match(segment, ""); err != nil {
				return nil, fmt.Errorf("invalid specification pattern %q: %w", pattern, err)
			}
		}
		globs = append(globs, segments)
	}
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if root == file {
			return nil
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		source := filepath.ToSlash(relative)
		segments := strings.Split(source, "/")
		if entry.IsDir() {
			if skipDiscoveryDirectory(entry.Name()) || source == "openspec/changes" {
				return filepath.SkipDir
			}
			for _, glob := range globs {
				if matchesSpecPath(glob, segments, true) {
					info, err := entry.Info()
					if err != nil {
						return err
					}
					if !isLink(info) {
						return nil
					}
					break
				}
			}
			return filepath.SkipDir
		}
		lower := strings.ToLower(source)
		native := strings.HasSuffix(lower, ".vt.yaml") || strings.HasSuffix(lower, ".vt.yml")
		torqueExport := strings.HasSuffix(lower, ".spectorque.json")
		if !entry.Type().IsRegular() || automatic &&
			((!native && !torqueExport && !strings.HasSuffix(lower, ".md")) ||
				strings.HasPrefix(source, "openspec/specs/") && entry.Name() == "spec.md") {
			return nil
		}
		for _, glob := range globs {
			if !matchesSpecPath(glob, segments, false) {
				continue
			}
			if err := checkLocation(file, false); err != nil {
				return err
			}
			if !automatic {
				found, err := readExplicitSource(file, source, importer)
				if err != nil {
					return err
				}
				items = append(items, found...)
				break
			}
			read := requirements.ReadMarkdown
			if native {
				read = requirements.ReadNative
			} else if torqueExport {
				read = requirements.ReadSpecTorqueExport
			} else if entry.Name() == "AGENTS.md" || requirements.ZeeSpecDimension(source) != "" {
				found, recognized, err := requirements.ReadZeeSpec(file, source)
				if err != nil {
					return err
				}
				if recognized {
					items = append(items, found...)
					break
				}
			} else if requirements.IsBMADDocument(source) {
				read = requirements.ReadBMAD
			} else if len(segments) >= 4 && segments[len(segments)-4] == ".kiro" && segments[len(segments)-3] == "specs" && entry.Name() == "requirements.md" {
				read = requirements.ReadKiroRequirements
			} else if len(segments) >= 4 && segments[len(segments)-4] == ".kiro" && segments[len(segments)-3] == "specs" && entry.Name() == "bugfix.md" {
				read = requirements.ReadKiroBugfix
			} else if len(segments) >= 3 && segments[len(segments)-3] == "kitty-specs" && entry.Name() == "spec.md" {
				read = requirements.ReadSpecKitty
			} else if entry.Name() == "spec.md" {
				torque, recognized, err := requirements.ReadSpecTorqueMarkdown(file, source)
				if err != nil {
					return err
				}
				if recognized {
					items = append(items, torque...)
					break
				}
				found, recognized, err := requirements.ReadSpecKit(file, source)
				if err != nil {
					return err
				}
				if recognized {
					items = append(items, found...)
					break
				}
			}
			found, err := read(file, source)
			if err != nil {
				return err
			}
			items = append(items, found...)
			break
		}
		return nil
	})
	return requirements.DeduplicateSpecTorque(requirements.PreferZeeSpecSources(items)), err
}

func scanOpenSpec(root string) ([]requirements.Requirement, error) {
	dir := filepath.Join(root, "openspec")
	for _, path := range []string{dir, filepath.Join(dir, "specs")} {
		if err := checkLocation(path, true); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
	}
	return requirements.DiscoverOpenSpec(root)
}

// matchesSpecPath also checks directory prefixes so unrelated trees can be skipped.
func matchesSpecPath(glob, segments []string, prefix bool) bool {
	matches := make([]bool, len(segments)+1)
	matches[0] = true
	for _, part := range glob {
		if part == "**" {
			for i := 1; i < len(matches); i++ {
				matches[i] = matches[i] || matches[i-1]
			}
		} else {
			for i := len(segments); i > 0; i-- {
				matched, _ := path.Match(part, segments[i-1])
				// The route folder app/[id] is a real name that, read as a pattern,
				// would not match itself.
				matches[i] = matches[i-1] && (matched || part == segments[i-1])
			}
			matches[0] = false
		}
		if prefix && matches[len(segments)] {
			return true
		}
	}
	return matches[len(segments)]
}
