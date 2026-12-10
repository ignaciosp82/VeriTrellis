package requirements

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const FormatNative = "VeriTrellis YAML"

var nativeID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]*$`)

func ReadNative(path, source string) ([]Requirement, error) {
	items, err := readNative(path, source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", source, err)
	}
	return items, nil
}

func readNative(path, source string) ([]Requirement, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	const maxBytes = 4 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, errors.New("native document exceeds 4 MiB")
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("expected a single YAML document")
	}
	if len(document.Content) != 1 {
		return nil, errors.New("expected a native requirements document")
	}
	root := document.Content[0]
	fields, err := nativeFields(root, "format", "schema_version", "requirements")
	if err != nil {
		return nil, err
	}
	marker := fields["format"]
	if marker == nil || marker.Kind != yaml.ScalarNode || marker.Tag != "!!str" || marker.Value != "veritrellis" {
		return nil, fmt.Errorf("line %d: expected format: veritrellis", root.Line)
	}
	version := fields["schema_version"]
	if version == nil {
		return nil, fmt.Errorf("line %d: schema_version is required", root.Line)
	}
	var number int
	if version.Kind != yaml.ScalarNode || version.Tag != "!!int" || version.Decode(&number) != nil || number != 1 {
		return nil, fmt.Errorf("line %d: unsupported schema_version %q; expected integer 1", version.Line, version.Value)
	}
	list := fields["requirements"]
	if list == nil || list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("line %d: requirements must be a sequence", root.Line)
	}
	items := make([]Requirement, 0, len(list.Content))
	for _, entry := range list.Content {
		fields, err := nativeFields(entry, "id", "title", "description", "criteria")
		if err != nil {
			return nil, err
		}
		item, err := nativeItem(entry, fields)
		if err != nil {
			return nil, err
		}
		requirement := Requirement{Item: item, Source: source, Format: FormatNative}
		if criteria := fields["criteria"]; criteria != nil {
			if criteria.Kind != yaml.SequenceNode {
				return nil, fmt.Errorf("line %d: criteria must be a sequence", criteria.Line)
			}
			for _, entry := range criteria.Content {
				fields, err := nativeFields(entry, "id", "title", "description")
				if err != nil {
					return nil, err
				}
				criterion, err := nativeItem(entry, fields)
				if err != nil {
					return nil, err
				}
				requirement.Criteria = append(requirement.Criteria, criterion)
			}
		}
		items = append(items, requirement)
	}
	return items, nil
}

func nativeFields(node *yaml.Node, allowed ...string) (map[string]*yaml.Node, error) {
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: expected a mapping", node.Line)
	}
	fields := make(map[string]*yaml.Node, len(allowed))
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || !slices.Contains(allowed, key.Value) {
			return nil, fmt.Errorf("line %d: unknown field %q", key.Line, key.Value)
		}
		if fields[key.Value] != nil {
			return nil, fmt.Errorf("line %d: duplicate field %q", key.Line, key.Value)
		}
		fields[key.Value] = node.Content[i+1]
	}
	return fields, nil
}

func nativeItem(node *yaml.Node, fields map[string]*yaml.Node) (Item, error) {
	id := fields["id"]
	if id == nil || id.Kind != yaml.ScalarNode || id.Tag != "!!str" || !nativeID.MatchString(id.Value) {
		return Item{}, fmt.Errorf("line %d: id must start with an ASCII letter and contain only letters, digits, dots, underscores or hyphens", node.Line)
	}
	title := fields["title"]
	if title == nil || title.Kind != yaml.ScalarNode || title.Tag != "!!str" || strings.TrimSpace(title.Value) == "" {
		return Item{}, fmt.Errorf("line %d: title must be a nonempty string", node.Line)
	}
	var body string
	if description := fields["description"]; description != nil {
		if description.Kind != yaml.ScalarNode || description.Tag != "!!str" {
			return Item{}, fmt.Errorf("line %d: description must be a string", description.Line)
		}
		body = strings.TrimSpace(description.Value)
	}
	return Item{Key: "id:" + id.Value, ExternalID: id.Value, Title: strings.TrimSpace(title.Value), Body: body, Line: id.Line}, nil
}
