package requirements

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type Item struct {
	Key, ExternalID, Title, Body string
	Line                         int
}

type Requirement struct {
	Item
	Source   string
	Format   string
	Criteria []Item
}

var identifiedHeading = regexp.MustCompile(`^([A-Z][A-Z0-9]*(?:-[0-9]+)+)[[:space:]]+(.+)$`)

func DiscoverOpenSpec(root string) ([]Requirement, error) {
	dir := filepath.Join(root, "openspec", "specs")
	var found []Requirement
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) && path == dir {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.Name() != "spec.md" || !entry.Type().IsRegular() {
			return nil
		}
		source, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		items, err := ReadOpenSpec(path, filepath.ToSlash(source))
		if err != nil {
			return err
		}
		found = append(found, items...)
		return nil
	})
	return found, err
}

// ReadOpenSpec reads the Requirements section of an OpenSpec document.
func ReadOpenSpec(path, source string) ([]Requirement, error) {
	doc := markdownDocument{source: source, format: FormatOpenSpec}
	var comment, hasPurpose bool
	var sectionDepth, requirementDepth, scenarioDepth int
	unlabelled := map[int]bool{}
	err := walkMarkdown(path, source, func(line int, text, raw string) {
		if comment || strings.HasPrefix(text, "<!--") {
			comment = !strings.Contains(text, "-->")
			return
		}
		// OpenSpec matches headings at the start of the original line.
		// The shared walker trims indentation and masks fenced code.
		if !strings.HasPrefix(raw, "#") {
			doc.addBody(raw)
			return
		}
		depth, heading := markdownHeading(text)
		// A heading belongs to the nearest shallower heading. OpenSpec
		// allows skipped levels, so a scenario need not be level four.
		switch {
		case depth > 0 && (sectionDepth == 0 || depth <= sectionDepth):
			doc.endRequirement()
			sectionDepth = 0
			// A document title such as "# Requirements" is not a section.
			if depth == 1 {
				return
			}
			hasPurpose = hasPurpose || strings.EqualFold(heading, "Purpose")
			if strings.EqualFold(heading, "Requirements") {
				sectionDepth = depth
			}
			return
		case depth > sectionDepth:
			if doc.requirement == nil || depth <= requirementDepth {
				title, ok := cutLabel(heading, "Requirement:")
				doc.startRequirement(makeItem(title, line))
				unlabelled[line] = !ok
				requirementDepth, scenarioDepth = depth, 0
				return
			}
			if scenarioDepth == 0 || depth <= scenarioDepth {
				title, _ := cutLabel(heading, "Scenario:")
				doc.startCriterion(makeItem(title, line))
				scenarioDepth = depth
				return
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	// Full specs omit empty scenarios. Legacy fragments without Purpose
	// use heading-only criteria. Preserve missing names as import conflicts.
	if hasPurpose {
		for i := range doc.found {
			r := &doc.found[i]
			r.Criteria = slices.DeleteFunc(r.Criteria, func(c Item) bool {
				return c.Title != "" && c.Body == ""
			})
		}
	}
	// A heading without its label and without scenarios is a section of notes.
	found := slices.DeleteFunc(doc.found, func(item Requirement) bool {
		return unlabelled[item.Line] && len(item.Criteria) == 0
	})
	return found, err
}

// cutLabel removes a label in any case. OpenSpec also reads a heading without
// its label as a requirement or a scenario, so vt must not leave it out.
func cutLabel(heading, label string) (string, bool) {
	if len(heading) >= len(label) && strings.EqualFold(heading[:len(label)], label) {
		return heading[len(label):], true
	}
	return heading, false
}

func makeItem(title string, line int) Item {
	title = strings.TrimSpace(title)
	if match := identifiedHeading.FindStringSubmatch(title); match != nil {
		return Item{Key: "id:" + match[1], ExternalID: match[1], Title: match[2], Line: line}
	}
	return Item{Key: "title:" + title, Title: title, Line: line}
}
