package requirements

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	FormatOpenSpec = "OpenSpec"
	FormatMarkdown = "Markdown"
)

type markdownDocument struct {
	source, format string
	found          []Requirement
	requirement    *Requirement
	item           *Item
	body           strings.Builder
}

func (doc *markdownDocument) startRequirement(item Item) {
	doc.flush()
	doc.found = append(doc.found, Requirement{Item: item, Source: doc.source, Format: doc.format})
	doc.requirement = &doc.found[len(doc.found)-1]
	doc.item = &doc.requirement.Item
}

func (doc *markdownDocument) startCriterion(item Item) {
	doc.flush()
	doc.requirement.Criteria = append(doc.requirement.Criteria, item)
	doc.item = &doc.requirement.Criteria[len(doc.requirement.Criteria)-1]
}

func (doc *markdownDocument) flush() {
	if doc.item != nil {
		doc.item.Body = strings.TrimSpace(doc.body.String())
	}
	doc.body.Reset()
}

func (doc *markdownDocument) endRequirement() {
	doc.flush()
	doc.requirement, doc.item = nil, nil
}

func (doc *markdownDocument) addBody(raw string) {
	if doc.item != nil {
		doc.body.WriteString(raw)
		doc.body.WriteByte('\n')
	}
}

// walkMarkdown gives parsers the original text and one-based source line.
// Structural text is blank within code blocks. Ignored regions are omitted.
func walkMarkdown(path, source string, visit func(line int, text, raw string)) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return walkMarkdownReader(file, source, visit)
}

// splitMarkdownLine accepts LF, CRLF and bare CR. Wait for the next byte
// when a CR lands at the buffer boundary so CRLF counts as one line.
func splitMarkdownLine(data []byte, atEOF bool) (int, []byte, error) {
	i := bytes.IndexAny(data, "\r\n")
	if i < 0 {
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	}
	if data[i] == '\r' {
		if i+1 == len(data) && !atEOF {
			return 0, nil, nil
		}
		if i+1 < len(data) && data[i+1] == '\n' {
			return i + 2, data[:i], nil
		}
	}
	return i + 1, data[:i], nil
}

func walkMarkdownReader(reader io.Reader, source string, visit func(line int, text, raw string)) error {
	var fence string
	var ignored int
	scanner := bufio.NewScanner(reader)
	scanner.Split(splitMarkdownLine)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		raw := scanner.Text()
		if line == 1 {
			// Editors on Windows often prefix UTF-8 files with a byte order mark.
			raw = strings.TrimPrefix(raw, "\uFEFF")
		}
		text := strings.TrimSpace(raw)
		switch {
		case fence != "":
			if suffix, ok := strings.CutPrefix(text, fence); ok && strings.Trim(suffix, string(fence[0])+" \t") == "" {
				fence = ""
			}
			text = ""
		case opensFence(text):
			fence = text[:len(text)-len(strings.TrimLeft(text, string(text[0])))]
			text = ""
		case text == "<!-- veritrellis:ignore -->":
			ignored++
			continue
		case text == "<!-- veritrellis:resume -->":
			ignored = max(0, ignored-1)
			continue
		}
		if ignored == 0 {
			visit(line, text, raw)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	return nil
}

// opensFence reports whether a line starts a code block. Text such as
// ```code``` is inline code: only a tilde fence can have backticks after it.
func opensFence(text string) bool {
	return strings.HasPrefix(text, "~~~") ||
		strings.HasPrefix(text, "```") && !strings.Contains(strings.TrimLeft(text, "`"), "`")
}

var markdownID = regexp.MustCompile(`^((?:REQ|CA|AC|SC)-[0-9]+(?:-[0-9]+)*)(?:[[:space:]]*[:.][[:space:]]*|[[:space:]]*[-–—][[:space:]]+|[[:space:]]+)(.+)$`)
var numberedSectionPrefix = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*\.?\s+`)

func ReadMarkdown(path, source string) ([]Requirement, error) {
	doc := markdownDocument{source: source, format: FormatMarkdown}
	var requirementLevel int
	err := walkMarkdown(path, source, func(line int, text, raw string) {
		heading, title := markdownHeading(text)
		if heading > 0 {
			item, ok := markdownItem(title, line)
			if ok && doc.requirement != nil && heading > requirementLevel && isCriterionID(item.ExternalID) {
				doc.startCriterion(item)
				return
			}
			if ok && (strings.HasPrefix(item.ExternalID, "REQ-") || strings.HasPrefix(item.ExternalID, "CA-")) {
				doc.startRequirement(item)
				requirementLevel = heading
				return
			}
			if doc.requirement != nil && heading <= requirementLevel {
				doc.endRequirement()
			}
		}
		if doc.requirement != nil {
			if bullet, ok := markdownListItem(text); ok {
				if item, ok := markdownItem(bullet, line); ok && isCriterionID(item.ExternalID) {
					doc.startCriterion(item)
					return
				}
			}
		}
		doc.addBody(raw)
	})
	doc.flush()
	return doc.found, err
}

// closingHashes is the optional end of a heading such as "## Title ##".
var closingHashes = regexp.MustCompile(`[ \t]+#+[ \t]*$`)

// markdownHeading returns the level and title of a heading, or level 0. Any
// space may follow the hashes, because editors also write tabs and
// non-breaking spaces there.
func markdownHeading(text string) (int, string) {
	title := strings.TrimLeft(text, "#")
	depth := len(text) - len(title)
	first, _ := utf8.DecodeRuneInString(title)
	if depth == 0 || depth > 6 || !unicode.IsSpace(first) {
		return 0, ""
	}
	return depth, strings.TrimSpace(closingHashes.ReplaceAllString(title, ""))
}

func markdownItem(text string, line int) (Item, bool) {
	match := markdownID.FindStringSubmatch(text)
	if match == nil {
		return Item{}, false
	}
	id, title := match[1], strings.TrimSpace(match[2])
	return Item{Key: "id:" + id, ExternalID: id, Title: title, Line: line}, title != ""
}

func markdownListItem(text string) (string, bool) {
	for _, prefix := range []string{"- ", "* ", "+ "} {
		if item, ok := strings.CutPrefix(text, prefix); ok {
			return strings.TrimSpace(item), true
		}
	}
	return "", false
}

func isCriterionID(id string) bool {
	return strings.HasPrefix(id, "AC-") || strings.HasPrefix(id, "CA-") || strings.HasPrefix(id, "SC-")
}
