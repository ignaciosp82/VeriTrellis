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
	err = walkMarkdown(path, source, func(line int, text, raw string) {
		depth, title := markdownHeading(text)
		switch depth {
		case 1, 2:
			doc.endRequirement()
			section = numberedSectionPrefix.ReplaceAllString(title, "")
			sectionLine = line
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
			parts := kittyRow.FindStringSubmatch(text)
			if parts != nil && strings.HasPrefix(parts[1], idPrefix) {
				title := strings.ReplaceAll(parts[2], `\|`, "|")
				if idPrefix == "SC-" {
					if doc.requirement == nil {
						doc.startRequirement(identifiedItem(source+"#success-criteria", "Success Criteria", sectionLine))
					}
					doc.startCriterion(identifiedItem(parts[1], title, line))
				} else {
					doc.startRequirement(identifiedItem(source+"#"+parts[1], title, line))
				}
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}
