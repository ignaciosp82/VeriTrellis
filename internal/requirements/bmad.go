package requirements

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

const FormatBMAD = "BMAD"

var (
	bmadStoryHeading = regexp.MustCompile(`(?i)^Story\s+([0-9]+(?:\.[0-9]+)*)\s*[:–—-]\s*(.+)$`)
	bmadStoryFile    = regexp.MustCompile(`^[0-9]+[.-][0-9]+[.-]`)
	bmadDeclaration  = regexp.MustCompile(`^\*{0,2}((?:E[0-9]+-(?:REQ|FR|NFR)-?[0-9]+|(?:REQ|NFR|FR|AC)-?[0-9]+|R[0-9]+))\*{0,2}(?:[[:space:]]+(\([^)]*\)))?\s*(?:[:–—]|-\s)\s*\*{0,2}(.+)$`)
)

func IsBMADDocument(source string) bool {
	if !slices.Contains(strings.Split(source, "/"), "_bmad-output") {
		return false
	}
	name := path.Base(source)
	return name == "prd.md" || name == "epics.md" || strings.HasPrefix(name, "prd-") ||
		strings.HasPrefix(name, "epic-") || bmadStandaloneStory(name)
}

func bmadStandaloneStory(name string) bool {
	return (strings.HasPrefix(name, "story-") || bmadStoryFile.MatchString(name)) &&
		!strings.HasSuffix(name, "-plan.md") && !strings.HasSuffix(name, "-status.md")
}

func ReadBMAD(file, source string) ([]Requirement, error) {
	doc := markdownDocument{source: source, format: FormatBMAD}
	var storyDepth, position int
	var acceptance, declarations bool
	err := walkMarkdown(file, source, func(line int, text, raw string) {
		depth, title := markdownHeading(text)
		if depth > 0 {
			parts := bmadStoryHeading.FindStringSubmatch(title)
			if parts != nil || depth == 1 && bmadStandaloneStory(path.Base(source)) {
				id := "story"
				if parts != nil {
					id, title = "story-"+parts[1], parts[2]
				}
				doc.startRequirement(identifiedItem(source+"#"+id, title, line))
				storyDepth, position = depth, 0
				acceptance, declarations = false, false
				return
			}
			if storyDepth > 0 && depth <= storyDepth {
				storyDepth = 0
			}
			if storyDepth == 0 {
				doc.endRequirement()
			} else if doc.item != &doc.requirement.Item {
				doc.flush()
				doc.item = nil
			}
			title = strings.ToLower(numberedSectionPrefix.ReplaceAllString(title, ""))
			acceptance = storyDepth > 0 && title == "acceptance criteria"
			declarations = title == "requirements" || title == "functional requirements" || title == "non-functional requirements"
			return
		}
		entry, listed := markdownListItem(text)
		if !listed {
			entry = text
		}
		if storyDepth > 0 && strings.EqualFold(strings.TrimSuffix(strings.ReplaceAll(entry, "**", ""), ":"), "Acceptance Criteria") {
			acceptance, declarations = true, false
			return
		}
		if acceptance {
			if parts := kiroNumbered.FindStringSubmatch(entry); parts != nil && strings.HasPrefix(entry, parts[1]+".") {
				entry, listed = parts[2], true
			}
		}
		if acceptance || declarations {
			if parts := bmadDeclaration.FindStringSubmatch(entry); parts != nil {
				title := strings.TrimSpace(parts[3])
				item := identifiedItem(parts[1], title, line)
				if storyDepth > 0 {
					doc.startCriterion(item)
				} else {
					doc.startRequirement(identifiedItem(source+"#"+parts[1], title, line))
				}
				if parts[2] != "" {
					doc.addBody(parts[2])
				}
				return
			}
		}
		if acceptance {
			plain := strings.ToLower(strings.ReplaceAll(entry, "**", ""))
			switch {
			case strings.HasPrefix(plain, "when "), strings.HasPrefix(plain, "then "), strings.HasPrefix(plain, "and "):
				doc.addBody(raw)
				return
			case strings.HasPrefix(plain, "given "), listed:
				position++
				doc.startCriterion(identifiedItem(fmt.Sprintf("scenario-%d", position), entry, line))
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}
