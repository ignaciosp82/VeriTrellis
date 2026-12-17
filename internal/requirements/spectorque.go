package requirements

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const FormatSpecTorque = "SpecTorque"

var torqueID = regexp.MustCompile(`^\*{0,2}((?:FR|RF|NFR|RNF|REQ|SC|AC)-?[0-9]+)\*{0,2}:\s*\*{0,2}\s*(.+)$`)

func ReadSpecTorqueMarkdown(file, source string) ([]Requirement, bool, error) {
	stream, err := os.Open(file)
	if err != nil {
		return nil, false, err
	}
	defer stream.Close()
	return parseSpecTorque(stream, source)
}

func parseSpecTorque(stream io.Reader, source string) ([]Requirement, bool, error) {
	doc := markdownDocument{source: source, format: FormatSpecTorque}
	var marked, applicable, acceptance, requirements, paragraphBreak, grouped bool
	var acceptanceLine, position int
	err := walkMarkdownReader(stream, source, func(line int, text, raw string) {
		if text == "Schema: spectorque-1" {
			marked = true
			return
		}
		if !marked {
			return
		}
		depth, title := markdownHeading(text)
		if acceptance && depth > 2 {
			// Subheadings group criteria; only listed or identified entries
			// below them become criteria.
			doc.flush()
			doc.item = nil
			paragraphBreak, grouped = false, true
			return
		}
		if depth > 0 && depth <= 2 {
			doc.endRequirement()
			switch strings.ToLower(title) {
			case "requirements", "requisitos", "functional requirements", "requisitos funcionales",
				"non-functional requirements", "requisitos no funcionales":
				requirements, acceptance, applicable = true, false, true
			case "acceptance criteria", "criterios de aceptación":
				requirements, acceptance, applicable, grouped = false, true, true, false
				acceptanceLine = line
			default:
				requirements, acceptance = false, false
			}
			return
		}
		entry, listed := markdownListItem(text)
		if !listed {
			entry = text
		}
		parts := torqueID.FindStringSubmatch(entry)
		if requirements && parts != nil {
			doc.startRequirement(identifiedItem(source+"#"+parts[1], parts[2], line))
			return
		}
		if acceptance && text != "" && !strings.HasPrefix(text, "|") && !strings.HasPrefix(text, "[NEEDS CLARIFICATION:") &&
			!strings.HasPrefix(text, "[PENDIENTE DE ACLARAR:") && (listed || parts != nil || !grouped && (doc.item == nil || paragraphBreak)) {
			if doc.requirement == nil {
				doc.startRequirement(identifiedItem(source+"#acceptance", "Acceptance criteria", acceptanceLine))
			}
			position++
			id := fmt.Sprintf("scenario-%d", position)
			if parts != nil {
				id, entry = parts[1], parts[2]
			}
			doc.startCriterion(identifiedItem(id, entry, line))
			paragraphBreak = false
			return
		}
		if acceptance {
			paragraphBreak = strings.TrimSpace(raw) == ""
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, marked && applicable, err
}

func ReadSpecTorqueExport(file, source string) ([]Requirement, error) {
	stream, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	const limit = 16 << 20
	reader := &io.LimitedReader{R: stream, N: limit + 1}
	decoder := json.NewDecoder(reader)
	var export struct {
		Artifacts *[]struct {
			Path     string  `json:"path"`
			Role     string  `json:"role"`
			Content  *string `json:"content"`
			Archived bool    `json:"archived"`
		} `json:"artifacts"`
	}
	if err := decoder.Decode(&export); err != nil {
		return nil, fmt.Errorf("%s: invalid SpecTorque export: %w", source, err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) || reader.N == 0 {
		return nil, fmt.Errorf("%s: expected one SpecTorque export of at most 16 MiB", source)
	}
	if export.Artifacts == nil {
		return nil, fmt.Errorf("%s: SpecTorque export requires an artifacts array", source)
	}
	var items []Requirement
	for _, artifact := range *export.Artifacts {
		if artifact.Role != "spec" || artifact.Archived {
			continue
		}
		if artifact.Content == nil {
			return nil, fmt.Errorf("%s: SpecTorque artifact %q has no embedded specification content", source, artifact.Path)
		}
		if !filepath.IsLocal(artifact.Path) || strings.ContainsAny(artifact.Path, "\\:#") ||
			path.Clean(artifact.Path) != artifact.Path || !strings.EqualFold(path.Ext(artifact.Path), ".md") {
			return nil, fmt.Errorf("%s: invalid SpecTorque artifact path %q", source, artifact.Path)
		}
		found, recognized, err := parseSpecTorque(strings.NewReader(*artifact.Content), artifact.Path)
		if err != nil {
			return nil, err
		}
		if recognized {
			items = append(items, found...)
		}
	}
	return items, nil
}

func DeduplicateSpecTorque(items []Requirement) []Requirement {
	type identity struct{ source, key string }
	seen := make(map[identity]Requirement)
	return slices.DeleteFunc(items, func(item Requirement) bool {
		if item.Format != FormatSpecTorque {
			return false
		}
		id := identity{item.Source, item.Key}
		if previous, ok := seen[id]; ok {
			return previous.Item == item.Item && slices.Equal(previous.Criteria, item.Criteria)
		}
		seen[id] = item
		return false
	})
}
