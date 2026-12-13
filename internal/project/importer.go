package project

import (
	"fmt"
	"strings"

	"veritrellis/internal/requirements"
)

func readExplicitSource(file, source, importer string) ([]requirements.Requirement, error) {
	lower := strings.ToLower(source)
	var items []requirements.Requirement
	var err error
	switch {
	case importer == "native" && (strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml")):
		items, err = requirements.ReadNative(file, source)
	case importer == "spectorque" && strings.HasSuffix(lower, ".json"):
		items, err = requirements.ReadSpecTorqueExport(file, source)
	case strings.HasSuffix(lower, ".md"):
		switch importer {
		case "openspec":
			items, err = requirements.ReadOpenSpec(file, source)
		case "markdown":
			items, err = requirements.ReadMarkdown(file, source)
		case "spec-kit":
			items, _, err = requirements.ReadSpecKit(file, source)
		case "spec-kitty":
			items, err = requirements.ReadSpecKitty(file, source)
		case "kiro":
			items, err = requirements.ReadKiroRequirements(file, source)
			if err == nil && len(items) == 0 {
				items, err = requirements.ReadKiroBugfix(file, source)
			}
		case "bmad":
			items, err = requirements.ReadBMAD(file, source)
		case "zeespec":
			items, _, err = requirements.ReadZeeSpec(file, source)
		case "spectorque":
			items, _, err = requirements.ReadSpecTorqueMarkdown(file, source)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("importer %q could not read %q: %w", importer, source, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("importer %q found no compatible requirements in %q", importer, source)
	}
	return items, nil
}
