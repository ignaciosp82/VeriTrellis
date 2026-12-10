package project

import (
	"context"
	"fmt"
	"slices"
)

type PathImpact struct {
	Requirements []string `json:"potentially_affected"`
	Unknown      []string `json:"unknown_impact"`
}

// AffectedRequirements reads explicit links for supplied paths without resolving test profiles.
func AffectedRequirements(ctx context.Context, root string, paths []string) (PathImpact, error) {
	result := PathImpact{Requirements: []string{}, Unknown: []string{}}
	if len(paths) == 0 || len(paths) > 500 {
		return result, fmt.Errorf("provide between 1 and 500 project-relative paths")
	}
	var files []string
	if err := appendMappedFiles(&files, "paths", paths); err != nil {
		return result, err
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return result, err
	}
	mappings, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return result, err
	}
	items, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return result, err
	}
	impacts := make(map[string]bool, len(files))
	for _, file := range files {
		impacts[file] = false
	}
	for _, item := range items {
		if err := attachTestLinks(mappings, &item); err != nil {
			return result, err
		}
		affected := markRequirementImpact(impacts, item)
		for _, criterion := range item.Criteria {
			affected = markCriterionImpact(impacts, criterion) || affected
			for _, link := range criterion.Tests {
				affected = markTestImpact(impacts, link) || affected
			}
		}
		if affected {
			result.Requirements = append(result.Requirements, item.ID)
		}
	}
	for _, file := range files {
		if !impacts[file] {
			result.Unknown = append(result.Unknown, file)
		}
	}
	slices.Sort(result.Requirements)
	return result, nil
}
