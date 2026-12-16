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
	err = walkMarkdown(path, source, func(line int, text, raw string) {
		depth, title := markdownHeading(text)
		switch depth {
		case 1, 2:
			doc.endRequirement()
			section = numberedSectionPrefix.ReplaceAllString(title, "")
			sectionLine = line
			headers = nil
			switch section {
			case "Functional Requirements":
				idPrefix = "FR-"
			case "Non-Functional Requirements":
				idPrefix = "NFR-"
			case "Constraints":
				idPrefix = "C-"
			case "Success Criteria":
				idPrefix = "SC-"
			default:
				idPrefix = ""
			}
			return
		case 3:
			if section == "User Scenarios and Testing" || section == "User Scenarios & Testing" {
				if parts := kittyScenario.FindStringSubmatch(title); parts != nil {
					if doc.requirement == nil {
						doc.startRequirement(identifiedItem(source+"#scenarios", "User Scenarios", sectionLine))
					}
					doc.startCriterion(identifiedItem("scenario-"+parts[1], parts[2], line))
				} else {
					doc.flush()
					doc.item = nil
				}
				return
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
					if doc.requirement == nil {
						doc.startRequirement(identifiedItem(source+"#success-criteria", "Success Criteria", sectionLine))
					}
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
