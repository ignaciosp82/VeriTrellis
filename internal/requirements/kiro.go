package requirements

import (
	"fmt"
	"regexp"
	"strings"
)

const FormatKiro = "Kiro"

var (
	kiroRequirement = regexp.MustCompile(`(?i)^Requirement\s+([0-9]+)(?:\s*[:–—-]\s*(.+))?$`)
	kiroNumbered    = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)*)(?:[.)])?\s+(.+)$`)
)

func ReadKiroRequirements(path, source string) ([]Requirement, error) {
	doc := markdownDocument{source: source, format: FormatKiro}
	var number string
	var acceptsCriteria bool
	err := walkMarkdown(path, source, func(line int, text, raw string) {
		depth, title := markdownHeading(text)
		switch {
		case depth > 0 && depth <= 3:
			doc.endRequirement()
			acceptsCriteria = false
			if depth != 3 {
				return
			}
			parts := kiroRequirement.FindStringSubmatch(title)
			if parts == nil {
				return
			}
			number = parts[1]
			name := parts[2]
			if name == "" {
				name = title
			}
			doc.startRequirement(identifiedItem(source+"#"+number, name, line))
			return
		case doc.requirement != nil && (depth == 4 || strings.HasPrefix(text, "**")):
			label := strings.Trim(strings.TrimSpace(strings.ReplaceAll(title, "**", "")), ":")
			if depth == 0 {
				label = strings.Trim(strings.ReplaceAll(text, "**", ""), ":")
			}
			if strings.EqualFold(label, "Acceptance Criteria") {
				acceptsCriteria = true
				return
			}
			if depth == 4 {
				acceptsCriteria = false
				doc.flush()
				doc.item = nil
				return
			}
		}
		if acceptsCriteria {
			if parts := kiroNumbered.FindStringSubmatch(text); parts != nil {
				id := parts[1]
				if !strings.Contains(id, ".") {
					id = number + "." + id
				}
				doc.startCriterion(identifiedItem(id, parts[2], line))
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}

func ReadKiroBugfix(path, source string) ([]Requirement, error) {
	doc := markdownDocument{source: source, format: FormatKiro}
	var group string
	var position int
	err := walkMarkdown(path, source, func(line int, text, raw string) {
		if depth, title := markdownHeading(text); depth > 0 && depth <= 3 {
			doc.endRequirement()
			position = 0
			title = numberedSectionPrefix.ReplaceAllString(title, "")
			switch {
			case strings.HasPrefix(strings.ToLower(title), "expected behavior"):
				group = "2"
				doc.startRequirement(identifiedItem(source+"#expected", title, line))
			case strings.HasPrefix(strings.ToLower(title), "unchanged behavior"):
				group = "3"
				doc.startRequirement(identifiedItem(source+"#unchanged", title, line))
			}
			return
		}
		if doc.requirement == nil {
			return
		}
		bullet, isBullet := markdownListItem(text)
		entry := text
		if isBullet {
			entry = bullet
		}
		if parts := kiroNumbered.FindStringSubmatch(entry); parts != nil {
			position++
			id := parts[1]
			if !strings.Contains(id, ".") {
				id = group + "." + id
			}
			doc.startCriterion(identifiedItem(id, parts[2], line))
			return
		}
		if isBullet {
			position++
			doc.startCriterion(identifiedItem(fmt.Sprintf("%s.%d", group, position), bullet, line))
			return
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}
