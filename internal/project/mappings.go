package project

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type mappingDocument struct {
	Tasks []struct {
		ID     string   `yaml:"id"`
		Title  string   `yaml:"title"`
		Source string   `yaml:"source"`
		Files  []string `yaml:"files"`
	} `yaml:"tasks"`
	Requirements []mappedRequirement `yaml:"requirements"`
}

type mappedRequirement struct {
	ID       string            `yaml:"id"`
	Tests    []string          `yaml:"tests"`
	Files    []string          `yaml:"files"`
	Tasks    []string          `yaml:"tasks"`
	Criteria []mappedCriterion `yaml:"criteria"`
}

type mappedCriterion struct {
	ID     string   `yaml:"id"`
	Tests  []string `yaml:"tests"`
	Files  []string `yaml:"files"`
	Tasks  []string `yaml:"tasks"`
	Manual bool     `yaml:"manual"`
}

func resolveTestLinks(root string, paths []string, result *RequirementDetails) error {
	docs, err := loadMappings(root, paths)
	if err != nil {
		return err
	}
	return attachTestLinks(docs, result)
}

type configuredMappings struct {
	path string
	mappingDocument
	byID      map[string][]int
	missingID bool
}

// Keep positions in source order. A blank ID stops attachment for every
// requirement, but diagnostics from matching entries before it take precedence.
func indexMappings(path string, doc mappingDocument) configuredMappings {
	index := configuredMappings{path: path, mappingDocument: doc, byID: make(map[string][]int, len(doc.Requirements))}
	for i, entry := range doc.Requirements {
		if strings.TrimSpace(entry.ID) == "" {
			index.missingID = true
			break
		}
		index.byID[entry.ID] = append(index.byID[entry.ID], i)
	}
	return index
}

type mappingSet struct {
	documents []configuredMappings
	tasks     map[string]TaskLink
}

func loadMappings(root string, paths []string) (mappingSet, error) {
	set := mappingSet{tasks: make(map[string]TaskLink)}
	for _, path := range paths {
		doc, err := readMappings(root, path)
		if err != nil {
			return mappingSet{}, fmt.Errorf("mapping %q: %w", path, err)
		}
		path = filepath.ToSlash(filepath.Clean(path))
		if err := doc.rejectLocalIDs(); err != nil {
			return mappingSet{}, fmt.Errorf("mapping %q: %w", path, err)
		}
		set.documents = append(set.documents, indexMappings(path, doc))
		for _, definition := range doc.Tasks {
			if strings.TrimSpace(definition.ID) == "" || strings.TrimSpace(definition.Title) == "" {
				return mappingSet{}, fmt.Errorf("mapping %q: task ID and title are required", path)
			}
			if previous, ok := set.tasks[definition.ID]; ok {
				return mappingSet{}, fmt.Errorf("mapping %q: duplicate task %q (already declared in %q)", path, definition.ID, previous.DeclaredIn)
			}
			task := TaskLink{ID: definition.ID, Title: definition.Title, DeclaredIn: path}
			if err := appendMappedFiles(&task.Files, path, definition.Files); err != nil {
				return mappingSet{}, err
			}
			if definition.Source != "" {
				var source []string
				if err := appendMappedFiles(&source, path, []string{definition.Source}); err != nil {
					return mappingSet{}, err
				}
				task.Source = source[0]
			}
			set.tasks[task.ID] = task
		}
	}
	return set, nil
}

// rejectLocalIDs refuses the row numbers of one database. In another clone they
// can name another criterion, which would then pass with tests that are not its own.
func (doc mappingDocument) rejectLocalIDs() error {
	for _, entry := range doc.Requirements {
		if strings.HasPrefix(entry.ID, localPrefix) {
			return fmt.Errorf("%q changes from one database to another; use the source file and the heading, such as \"openspec/specs/auth/spec.md#Login\"", entry.ID)
		}
		for _, criterion := range entry.Criteria {
			if strings.HasPrefix(criterion.ID, localPrefix) {
				return fmt.Errorf("%q in requirement %q changes from one database to another; use the heading of the scenario", criterion.ID, entry.ID)
			}
		}
	}
	return nil
}

func (set mappingSet) appendTaskLinks(links *[]TaskLink, path string, ids []string) error {
	for _, id := range ids {
		task, ok := set.tasks[id]
		if !ok {
			return fmt.Errorf("mapping %q: unknown task %q", path, id)
		}
		index := slices.IndexFunc(*links, func(link TaskLink) bool { return link.ID == id })
		if index < 0 {
			task.LinkedFrom = []string{path}
			*links = append(*links, task)
		} else if !slices.Contains((*links)[index].LinkedFrom, path) {
			(*links)[index].LinkedFrom = append((*links)[index].LinkedFrom, path)
		}
	}
	return nil
}

func attachTestLinks(set mappingSet, result *RequirementDetails) error {
	requirement := result.MappingID()
	criteria := make(map[string]*CriterionDetails, len(result.Criteria))
	for i := range result.Criteria {
		item := &result.Criteria[i]
		// An explicit ID wins over a heading with the same text.
		if _, taken := criteria[item.MappingID()]; !taken || item.MappingID() == item.ID {
			criteria[item.MappingID()] = item
		}
	}
	for _, doc := range set.documents {
		path := doc.path
		for _, i := range doc.byID[requirement] {
			entry := &doc.Requirements[i]
			if err := appendLinks(&result.Tests, path, entry.Tests); err != nil {
				return err
			}
			if err := appendMappedFiles(&result.Files, path, entry.Files); err != nil {
				return err
			}
			if err := set.appendTaskLinks(&result.Tasks, path, entry.Tasks); err != nil {
				return err
			}
			for _, mapping := range entry.Criteria {
				criterion, ok := criteria[mapping.ID]
				if !ok {
					return fmt.Errorf("mapping %q: unknown criterion %q for requirement %q", path, mapping.ID, requirement)
				}
				if err := appendLinks(&criterion.Tests, path, mapping.Tests); err != nil {
					return err
				}
				if err := appendMappedFiles(&criterion.Files, path, mapping.Files); err != nil {
					return err
				}
				if err := set.appendTaskLinks(&criterion.Tasks, path, mapping.Tasks); err != nil {
					return err
				}
				source := filepath.ToSlash(filepath.Clean(path))
				if mapping.Manual && !slices.Contains(criterion.ManualSources, source) {
					criterion.ManualSources = append(criterion.ManualSources, source)
				}
				if len(criterion.ManualSources) > 0 && len(criterion.Tests) > 0 {
					return fmt.Errorf("mapping %q: criterion %q in requirement %q mixes manual review and automated tests", path, mapping.ID, result.ID)
				}
			}
		}
		if doc.missingID {
			return fmt.Errorf("mapping %q: requirement ID is required", path)
		}
	}
	return nil
}

func appendMappedFiles(files *[]string, mapping string, paths []string) error {
	for _, file := range paths {
		// Brackets are part of real names, such as the route app/[id]/page.tsx.
		if !filepath.IsLocal(file) || filepath.Clean(file) == "." || strings.ContainsAny(file, "*?") {
			return fmt.Errorf("mapping %q: file %q must be an explicit project-relative path", mapping, file)
		}
		file = filepath.ToSlash(filepath.Clean(file))
		if !slices.Contains(*files, file) {
			*files = append(*files, file)
		}
	}
	return nil
}

func readMappings(root, relative string) (mappingDocument, error) {
	if !filepath.IsLocal(relative) || filepath.Clean(relative) == "." {
		return mappingDocument{}, errors.New("mapping path must name a file inside the project")
	}
	components := strings.Split(filepath.Clean(relative), string(filepath.Separator))
	path := root
	for i, component := range components {
		path = filepath.Join(path, component)
		if err := checkLocation(path, i < len(components)-1); err != nil {
			return mappingDocument{}, err
		}
	}

	file, err := os.Open(path)
	if err != nil {
		return mappingDocument{}, err
	}
	defer file.Close()
	const maxBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return mappingDocument{}, err
	}
	if len(data) > maxBytes {
		return mappingDocument{}, errors.New("mapping file exceeds 1 MiB")
	}
	return decodeMappings(data)
}

func appendLinks(links *[]TestLink, path string, selectors []string) error {
	for _, selector := range selectors {
		if strings.TrimSpace(selector) == "" {
			return fmt.Errorf("mapping %q: test selector is empty", path)
		}
		link := TestLink{Selector: selector, Source: filepath.ToSlash(filepath.Clean(path))}
		if !slices.Contains(*links, link) {
			*links = append(*links, link)
		}
	}
	return nil
}
