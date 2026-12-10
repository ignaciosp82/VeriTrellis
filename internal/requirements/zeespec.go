package requirements

import (
	"path"
	"slices"
	"strings"
)

const FormatZeeSpec = "ZeeSpec"

func ZeeSpecDimension(source string) string {
	dir, name := path.Split(source)
	if path.Base(dir) != ".spec" {
		return ""
	}
	dimension := strings.TrimSuffix(name, ".md")
	if name == dimension || !isZeeSpecDimension(dimension) {
		return ""
	}
	return dimension
}

func isZeeSpecDimension(dimension string) bool {
	switch dimension {
	case "what", "where", "when", "who", "why", "how", "upstream", "downstream":
		return true
	default:
		return false
	}
}

func ReadZeeSpec(file, source string) ([]Requirement, bool, error) {
	dimension := ZeeSpecDimension(source)
	isDimensionFile := dimension != ""
	doc := markdownDocument{source: source, format: FormatZeeSpec}
	var overview, export, instructions bool
	var descriptionDepth int
	err := walkMarkdown(file, source, func(line int, text, raw string) {
		if instructions {
			return
		}
		depth, title := markdownHeading(text)
		switch {
		case !isDimensionFile && depth == 1 && title == "SYSTEM SPECIFICATION OVERVIEW":
			overview = true
			return
		case !isDimensionFile && overview && depth == 2 && strings.HasPrefix(title, "DIMENSION:"):
			doc.endRequirement()
			descriptionDepth = 0
			dimension = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(title, "DIMENSION:")))
			if !isZeeSpecDimension(dimension) {
				dimension = ""
			} else {
				export = true
			}
			return
		case !isDimensionFile && overview && depth == 1 && title == "INSTRUCTIONS FOR THE AI AGENT":
			instructions = true
			doc.endRequirement()
			return
		case dimension != "" && depth == 2 && title == "Your Description":
			doc.startRequirement(identifiedItem(source+"#"+dimension, strings.ToUpper(dimension), line))
			descriptionDepth = depth
			return
		}
		if descriptionDepth == 0 {
			return
		}
		if depth > 0 && depth <= descriptionDepth {
			doc.endRequirement()
			descriptionDepth = 0
			return
		}
		if text == "[Replace this with your own description]" {
			return
		}
		entry, listed := markdownListItem(text)
		if depth > descriptionDepth {
			entry, listed = title, true
		}
		if listed {
			if item, ok := markdownItem(entry, line); ok && isCriterionID(item.ExternalID) {
				doc.startCriterion(item)
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	items := slices.DeleteFunc(doc.found, func(item Requirement) bool {
		return item.Body == "" && len(item.Criteria) == 0
	})
	return items, isDimensionFile || export, err
}

// PreferZeeSpecSources keeps a matching authored dimension in preference to
// the same text copied into the adjacent generated export.
func PreferZeeSpecSources(items []Requirement) []Requirement {
	sources := make(map[string]Requirement)
	for _, item := range items {
		if item.Format == FormatZeeSpec && ZeeSpecDimension(item.Source) != "" {
			sources[item.Source] = item
		}
	}
	return slices.DeleteFunc(items, func(item Requirement) bool {
		if item.Format != FormatZeeSpec || path.Base(item.Source) != "AGENTS.md" {
			return false
		}
		source, exists := sources[path.Join(path.Dir(item.Source), ".spec", strings.ToLower(item.Title)+".md")]
		return exists && item.Body == source.Body && slices.EqualFunc(item.Criteria, source.Criteria, func(a, b Item) bool {
			return a.ExternalID == b.ExternalID && a.Title == b.Title && a.Body == b.Body
		})
	})
}
