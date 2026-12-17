package requirements

import (
	"regexp"
	"strings"
)

const FormatSpecKitty = "Spec Kitty"

var (
	kittyScenario = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)*)\.?\s+(Scenario\s+.+)$`)
	kittyRow      = regexp.MustCompile(`^\|?\s*\*{0,2}((?:FR|NFR|C|SC)-[0-9]+)\*{0,2}\s*\|\s*((?:\\.|[^|\\])+)\|`)
)

func ReadSpecKitty(path, source string) ([]Requirement, error) {
	legacy, recognized, err := ReadSpecKit(path, source)
	if err != nil {
		return nil, err
	}
	if recognized && len(legacy) > 0 {
		for i := range legacy {
			legacy[i].Format = FormatSpecKitty
		}
		return legacy, nil
	}

	doc := markdownDocument{source: source, format: FormatSpecKitty}
	var section, idPrefix string
	var sectionLine int
	var headers []string
	var story, acceptance bool
	scenarios := -1
	err = walkMarkdown(path, source, func(line int, text, raw string) {
		depth, title := markdownHeading(text)
		if depth > 0 && depth <= 2 {
			doc.endRequirement()
			section, sectionLine = kittySectionName(title), line
			idPrefix, headers, story, acceptance = kittyPrefix(section), nil, false, false
			return
		}
		if depth == 3 {
			name := kittySectionName(title)
			story, acceptance = false, false
			switch {
			case kittyPrefix(name) != "":
				// Current missions nest requirement tables under "## Requirements".
				doc.endRequirement()
				idPrefix, headers = kittyPrefix(name), nil
				if idPrefix == "SC-" {
					sectionLine = line
				}
			case kittyScenarioSection(section):
				if parts := specKitStory.FindStringSubmatch(title); parts != nil {
					doc.startRequirement(identifiedItem(source+"#story-"+parts[1], parts[2], line))
					story = true
				} else if parts := kittyScenario.FindStringSubmatch(title); parts != nil {
					if scenarios < 0 {
						doc.startRequirement(identifiedItem(source+"#scenarios", "User Scenarios", sectionLine))
						scenarios = len(doc.found) - 1
					}
					doc.flush()
					doc.requirement = &doc.found[scenarios]
					doc.startCriterion(identifiedItem("scenario-"+parts[1], parts[2], line))
				} else {
					doc.endRequirement()
				}
			case idPrefix == "SC-":
				// Keep grouped outcomes under the single success criteria requirement.
				doc.flush()
				doc.item = nil
			default:
				doc.endRequirement()
				idPrefix, headers = "", nil
			}
			return
		}
		if story && doc.requirement != nil {
			if strings.ReplaceAll(text, "**", "") == "Acceptance Scenarios:" {
				acceptance = true
				return
			}
			if acceptance {
				if parts := specKitScenario.FindStringSubmatch(text); parts != nil {
					doc.startCriterion(identifiedItem("scenario-"+parts[1], parts[2], line))
					return
				}
				if text == "---" {
					doc.endRequirement()
					story = false
					return
				}
			}
		}
		if idPrefix == "SC-" {
			if bullet, ok := markdownListItem(text); ok {
				if parts := specKitBullet.FindStringSubmatch(bullet); parts != nil && strings.HasPrefix(parts[1], "SC-") {
					kittySuccess(&doc, source, sectionLine)
					doc.startCriterion(identifiedItem(parts[1], parts[2], line))
					return
				}
			}
		}
		if idPrefix != "" {
			cells := kittyCells(text)
			if len(cells) >= 2 && strings.EqualFold(cells[0], "ID") {
				headers = cells
				return
			}
			parts := kittyRow.FindStringSubmatch(text)
			if parts != nil && strings.HasPrefix(parts[1], idPrefix) {
				title := strings.TrimSpace(strings.ReplaceAll(parts[2], `\|`, "|"))
				if idPrefix == "SC-" {
					kittySuccess(&doc, source, sectionLine)
					doc.startCriterion(identifiedItem(parts[1], title, line))
				} else {
					doc.startRequirement(identifiedItem(source+"#"+parts[1], title, line))
				}
				for i, label := range headers {
					if i >= 2 && i < len(cells) && label != "" && cells[i] != "" {
						doc.addBody(label + ": " + cells[i])
					}
				}
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}

// kittySuccess reuses the mission's success criteria requirement across
// grouped outcome subsections.
func kittySuccess(doc *markdownDocument, source string, line int) {
	id := source + "#success-criteria"
	if doc.requirement != nil && doc.requirement.ExternalID == id {
		return
	}
	for i := range doc.found {
		if doc.found[i].ExternalID == id {
			doc.flush()
			doc.requirement = &doc.found[i]
			return
		}
	}
	doc.startRequirement(identifiedItem(id, "Success Criteria", line))
}

// kittySectionName drops section numbers and template hints such as
// "*(mandatory)*".
func kittySectionName(title string) string {
	title = numberedSectionPrefix.ReplaceAllString(title, "")
	if before, _, found := strings.Cut(title, " *("); found {
		title = before
	}
	return strings.TrimSpace(title)
}

func kittyPrefix(section string) string {
	switch section {
	case "Functional Requirements":
		return "FR-"
	case "Non-Functional Requirements":
		return "NFR-"
	case "Constraints":
		return "C-"
	case "Success Criteria":
		return "SC-"
	default:
		return ""
	}
}

func kittyScenarioSection(section string) bool {
	return section == "User Scenarios and Testing" || section == "User Scenarios & Testing"
}

func kittyCells(text string) []string {
	var cells []string
	var cell strings.Builder
	text = strings.TrimPrefix(strings.TrimSpace(text), "|")
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '\x5c' && i+1 < len(text) && text[i+1] == '|':
			cell.WriteByte('|')
			i++
		case text[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(text[i])
		}
	}
	if cell.Len() > 0 {
		cells = append(cells, strings.TrimSpace(cell.String()))
	}
	return cells
}
