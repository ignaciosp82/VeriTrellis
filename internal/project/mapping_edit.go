package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// mappingEdit is a reviewed change of one mapping file in the worktree.
type mappingEdit struct {
	path          string
	before, after []byte
}

var errMappingLayout = errors.New("vt cannot edit the layout of this mapping file; add the link by hand")

// planMappingEdit links tests to a criterion in the mapping file that already
// describes it, or in the first configured file. It changes no file.
func planMappingEdit(root string, cfg configuration, requirement, criterion string, tests []string) (mappingEdit, error) {
	if len(cfg.Paths.Mappings) == 0 {
		return mappingEdit{}, errors.New("configure paths.mappings before linking tests")
	}
	set, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return mappingEdit{}, err
	}
	best, rank := 0, 0
	for i, doc := range set.documents {
		for _, entry := range doc.Requirements {
			if entry.ID != requirement {
				continue
			}
			if rank < 1 {
				best, rank = i, 1
			}
			for _, item := range entry.Criteria {
				if item.ID == criterion && rank < 2 {
					best, rank = i, 2
				}
			}
		}
	}
	edit := mappingEdit{path: set.documents[best].path}
	if edit.before, err = readProjectFile(root, edit.path); err != nil {
		return mappingEdit{}, err
	}
	edit.after = edit.before
	for _, test := range tests {
		if edit.after, err = linkTest(edit.after, requirement, criterion, test); err != nil {
			return mappingEdit{}, fmt.Errorf("mapping %q: %w", edit.path, err)
		}
	}
	return edit, nil
}

// apply replaces the file if it still has the reviewed content.
func (edit mappingEdit) apply(root string) error {
	current, err := readProjectFile(root, edit.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, edit.before) {
		return fmt.Errorf("BLOCKED: %s changed after the review", edit.path)
	}
	target := filepath.Join(root, filepath.FromSlash(edit.path))
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(target), ".vt-mapping-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(edit.after)
	if err = errors.Join(err, temp.Chmod(info.Mode().Perm()), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}

// diff renders the change as one unified hunk.
func (edit mappingEdit) diff() string {
	before, after := splitLines(edit.before), splitLines(edit.after)
	start := 0
	for start < min(len(before), len(after)) && before[start] == after[start] {
		start++
	}
	end := 0
	for end < min(len(before), len(after))-start && before[len(before)-1-end] == after[len(after)-1-end] {
		end++
	}
	const context = 3
	from, tail := max(0, start-context), min(end, context)
	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n@@ -%d,%d +%d,%d @@\n", edit.path, edit.path,
		from+1, len(before)-end+tail-from, from+1, len(after)-end+tail-from)
	write := func(prefix string, lines []string) {
		for _, line := range lines {
			out.WriteString(prefix + strings.TrimRight(line, "\r\n") + "\n")
		}
	}
	write(" ", before[from:start])
	write("-", before[start:len(before)-end])
	write("+", after[start:len(after)-end])
	write(" ", before[len(before)-end:len(before)-end+tail])
	return out.String()
}

func splitLines(data []byte) []string {
	return slices.Collect(strings.Lines(string(data)))
}

// linkTest adds a test selector to a criterion and keeps every other byte of
// the file, including comments and layout. It fails rather than guess when the
// result would not hold exactly the requested link.
func linkTest(data []byte, requirement, criterion, test string) ([]byte, error) {
	want, err := decodeMappings(data)
	if err != nil {
		return nil, err
	}
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, errMappingLayout
	}
	editor := lineEditor{lines: splitLines(data)}
	editor.link(document.Content[0], requirement, criterion, test)
	after := []byte(strings.Join(editor.lines, ""))

	// The edit must equal the same change on the parsed document.
	r := slices.IndexFunc(want.Requirements, func(item mappedRequirement) bool { return item.ID == requirement })
	if r < 0 {
		r = len(want.Requirements)
		want.Requirements = append(want.Requirements, mappedRequirement{ID: requirement})
	}
	criteria := &want.Requirements[r].Criteria
	c := slices.IndexFunc(*criteria, func(item mappedCriterion) bool { return item.ID == criterion })
	if c < 0 {
		c = len(*criteria)
		*criteria = append(*criteria, mappedCriterion{ID: criterion})
	}
	(*criteria)[c].Tests = append((*criteria)[c].Tests, test)
	if got, err := decodeMappings(after); err != nil || !reflect.DeepEqual(got, want) {
		return nil, errMappingLayout
	}
	return after, nil
}

func decodeMappings(data []byte) (mappingDocument, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var document mappingDocument
	if err := decoder.Decode(&document); err != nil {
		return mappingDocument{}, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return mappingDocument{}, err
		}
		return mappingDocument{}, errors.New("expected a single YAML document")
	}
	return document, nil
}

// lineEditor inserts YAML at the positions of parsed nodes. Its caller checks
// the result, so an unexpected layout only has to leave the lines unusable or
// unchanged, never corrupt the file.
type lineEditor struct{ lines []string }

func (editor *lineEditor) link(root *yaml.Node, requirement, criterion, test string) {
	test = strconv.Quote(test)
	newCriterion := []string{"- id: " + yamlID(criterion), "  tests: [" + test + "]"}
	newRequirement := []string{"- id: " + yamlID(requirement), "  criteria:", "    " + newCriterion[0], "    " + newCriterion[1]}

	list := yamlChild(root, "requirements")
	item := yamlItem(list, requirement)
	if item == nil {
		editor.appendItem(root, list, "requirements", newRequirement)
		return
	}
	criteria := yamlChild(item, "criteria")
	entry := yamlItem(criteria, criterion)
	if entry == nil {
		editor.appendItem(item, criteria, "criteria", newCriterion)
		return
	}
	tests := yamlChild(entry, "tests")
	if tests != nil && tests.Kind == yaml.SequenceNode && tests.Style&yaml.FlowStyle != 0 {
		editor.insertFlow(tests, test)
		return
	}
	if tests == nil && entry.Style&yaml.FlowStyle == 0 {
		editor.insertAfter(editor.lastLine(entry), entry.Column, []string{"tests: [" + test + "]"})
		return
	}
	editor.appendItem(entry, tests, "tests", []string{"- " + test})
}

// appendItem adds an item to the block sequence under a key of parent, and
// starts the sequence when the key is missing or empty.
func (editor *lineEditor) appendItem(parent, list *yaml.Node, key string, item []string) {
	switch {
	case parent.Style&yaml.FlowStyle != 0:
	case list == nil:
		editor.insertAfter(editor.lastLine(parent), parent.Column, append([]string{key + ":"}, indentLines(item)...))
	case list.Kind == yaml.SequenceNode && list.Style&yaml.FlowStyle == 0 && len(list.Content) != 0:
		editor.insertAfter(editor.lastLine(list), list.Column, item)
	case list.Kind == yaml.SequenceNode && len(list.Content) == 0 || list.Tag == "!!null":
		// "key: []" and "key:" become a block sequence.
		if !editor.has(list.Line) {
			return
		}
		line := editor.lines[list.Line-1]
		if at := strings.Index(line, key+":"); at >= 0 {
			rest := strings.TrimPrefix(strings.TrimSpace(line[at+len(key)+1:]), "[]")
			if rest = strings.TrimSpace(rest); rest != "" {
				rest = " " + rest
			}
			editor.lines[list.Line-1] = line[:at] + key + ":" + rest + lineEnding(line)
			editor.insertAfter(list.Line, parent.Column, indentLines(item))
		}
	}
}

// has reports whether a node position is a line of the file. The parser puts
// some implicit empty nodes after the end.
func (editor *lineEditor) has(line int) bool { return line >= 1 && line <= len(editor.lines) }

func (editor *lineEditor) insertAfter(line, column int, text []string) {
	if !editor.has(line) || column < 1 {
		return
	}
	ending := lineEnding(editor.lines[line-1])
	if ending == "" {
		ending = "\n"
		if len(editor.lines) > 1 {
			ending = lineEnding(editor.lines[0])
		}
		editor.lines[line-1] += ending
	}
	added := make([]string, 0, len(text))
	for _, item := range text {
		added = append(added, strings.Repeat(" ", column-1)+item+ending)
	}
	editor.lines = slices.Insert(editor.lines, line, added...)
}

// insertFlow adds a value at the end of a flow sequence such as [a, "b"].
func (editor *lineEditor) insertFlow(list *yaml.Node, value string) {
	position := list
	if len(list.Content) != 0 {
		position = list.Content[len(list.Content)-1]
	}
	line, column := position.Line, position.Column
	if !editor.has(line) || column < 1 {
		return
	}
	runes := []rune(editor.lines[line-1])
	if position != list {
		column, value = min(column-1, len(runes)), ", "+value
		column += scalarLength(runes[column:], position.Style)
	}
	column = min(column, len(runes))
	editor.lines[line-1] = string(runes[:column]) + value + string(runes[column:])
}

func scalarLength(text []rune, style yaml.Style) int {
	quote := map[bool]rune{true: '"', false: '\''}[style&yaml.DoubleQuotedStyle != 0]
	quoted := style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0
	for i := 1; i < len(text); i++ {
		switch {
		case !quoted && strings.ContainsRune(",]\r\n", text[i]):
			return len([]rune(strings.TrimRight(string(text[:i]), " \t")))
		case quoted && quote == '"' && text[i] == '\\':
			i++
		case quoted && text[i] == quote:
			if quote == '\'' && i+1 < len(text) && text[i+1] == quote {
				i++
				continue
			}
			return i + 1
		}
	}
	return len(text)
}

func lineEnding(line string) string {
	return line[len(strings.TrimRight(line, "\r\n")):]
}

func indentLines(lines []string) []string {
	result := make([]string, len(lines))
	for i, line := range lines {
		result[i] = "  " + line
	}
	return result
}

var plainYAMLID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]*[0-9]$`)

func yamlID(id string) string {
	if plainYAMLID.MatchString(id) {
		return id
	}
	return strconv.Quote(id)
}

func yamlChild(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func yamlItem(list *yaml.Node, id string) *yaml.Node {
	if list == nil || list.Kind != yaml.SequenceNode {
		return nil
	}
	for _, item := range list.Content {
		if value := yamlChild(item, "id"); value != nil && value.Value == id {
			return item
		}
	}
	return nil
}

// lastLine finds the last line of a node. The parser gives no end position, so a
// flow list that closes on a later line than its last value is followed there.
func (editor *lineEditor) lastLine(node *yaml.Node) int {
	last := node.Line
	for _, child := range node.Content {
		last = max(last, editor.lastLine(child))
	}
	if node.Style&yaml.FlowStyle == 0 {
		return last
	}
	for line := last + 1; editor.has(line); line++ {
		text := strings.TrimSpace(editor.lines[line-1])
		if strings.HasPrefix(text, "]") || strings.HasPrefix(text, "}") {
			return line
		}
		if text != "" && text[0] != '#' && text[0] != ',' {
			break
		}
	}
	return last
}
