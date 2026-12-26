package requirements

import (
	"regexp"
	"strings"
)

const FormatSpecKit = "Spec Kit"

var (
	specKitStory    = regexp.MustCompile(`^User Story ([0-9]+)(?:\s+[-–—]|\s*:)\s+(.+)$`)
	specKitScenario = regexp.MustCompile(`^([0-9]+)[.)]\s+(.+)$`)
	specKitBullet   = regexp.MustCompile(`^(?:\*\*)?((?:FR|SC)-[0-9]+[a-z]?)(?:\*\*)?(?::|\s+[-–—]\s)\s*(?:\*\*)?\s*(.+)$`)
)

func ReadSpecKit(path, source string) ([]Requirement, bool, error) {
	doc := markdownDocument{source: source, format: FormatSpecKit}
	var section string
	var feature, functional, acceptance, comment bool
	var successLine int
	err := walkMarkdown(path, source, func(line int, text, raw string) {
		if comment || strings.HasPrefix(text, "<!--") {
			comment = !strings.Contains(text, "-->")
			return
		}
		depth, title := markdownHeading(text)
		switch depth {
		case 1:
			feature = feature || strings.HasPrefix(title, "Feature Specification:")
		case 2:
			doc.endRequirement()
			section, acceptance = "", false
			switch {
			case strings.HasPrefix(title, "User Scenarios & Testing"):
				section = "stories"
			case title == "Requirements" || strings.HasPrefix(title, "Requirements "):
				section = "requirements"
			case strings.HasPrefix(title, "Success Criteria"):
				section, successLine = "success", line
			}
			return
		case 3:
			acceptance = false
			if section == "success" {
				// Grouped outcomes stay under the single success criteria requirement.
				doc.flush()
				doc.item = nil
				return
			}
			doc.endRequirement()
			switch section {
			case "stories":
				if parts := specKitStory.FindStringSubmatch(title); parts != nil {
					doc.startRequirement(identifiedItem(source+"#story-"+parts[1], parts[2], line))
				}
			case "requirements":
				functional = functional || title == "Functional Requirements"
			}
			return
		}
		if section == "stories" && doc.requirement != nil {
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
					return
				}
			}
		}
		if bullet, ok := markdownListItem(text); ok {
			if parts := specKitBullet.FindStringSubmatch(bullet); parts != nil {
				switch {
				// Projects also group their FR items under headings of their own.
				case section == "requirements" && strings.HasPrefix(parts[1], "FR-"):
					doc.startRequirement(identifiedItem(source+"#"+parts[1], parts[2], line))
					return
				case section == "success" && strings.HasPrefix(parts[1], "SC-"):
					if doc.requirement == nil {
						doc.startRequirement(identifiedItem(source+"#success-criteria", "Success Criteria", successLine))
					}
					doc.startCriterion(identifiedItem(parts[1], parts[2], line))
					return
				}
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, feature && functional, err
}

func identifiedItem(id, title string, line int) Item {
	return Item{Key: "id:" + id, ExternalID: id, Title: strings.TrimSpace(title), Line: line}
}
