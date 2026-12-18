package project

import (
	"context"
	"fmt"
	"slices"
)

type PathImpact struct {
	Requirements []string `json:"potentially_affected"`
	Unknown      []string `json:"unknown_impact"`
	// Dependency graph results, present only when impact.graph is configured.
	UnknownReasons map[string]string `json:"unknown_reasons,omitempty"`
	Inferred       []InferredImpact  `json:"inferred,omitempty"`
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
	var reach *impactReach
	if cfg.Impact.Graph != "" {
		graph, _, err := readImpactGraph(ctx, root, cfg.Impact.Graph, "HEAD")
		if err != nil {
			return result, err
		}
		result.UnknownReasons, result.Inferred = map[string]string{}, []InferredImpact{}
		reach = newImpactReach(graph, files)
	}
	for _, item := range items {
		if err := attachTestLinks(mappings, &item); err != nil {
			return result, err
		}
		reach.resolveAll([]RequirementDetails{item})
		reqImpact := markRequirementImpact(impacts, item)
		affected := reqImpact
		reqInferred := reach.best(requirementAnchors(item)...)
		for _, criterion := range item.Criteria {
			explicit := markCriterionImpact(impacts, criterion) || reqImpact
			inferred := shorterPath(reqInferred, reach.best(criterionAnchors(criterion)...))
			for _, link := range criterion.Tests {
				explicit = markTestImpact(impacts, link) || explicit
				inferred = shorterPath(inferred, reach.best(testAnchors(link)...))
			}
			affected = affected || explicit
			if !explicit && inferred != nil {
				result.Inferred = append(result.Inferred, InferredImpact{Requirement: item.ID, Criterion: criterion.ID,
					Origin: inferred[0], Path: inferred})
			}
		}
		if affected {
			result.Requirements = append(result.Requirements, item.ID)
		}
	}
	for _, file := range files {
		if impacts[file] {
			continue
		}
		if reach == nil {
			result.Unknown = append(result.Unknown, file)
		} else if reason := reach.unknownReason(file); reason != "" {
			result.Unknown = append(result.Unknown, file)
			result.UnknownReasons[file] = reason
		}
	}
	slices.Sort(result.Requirements)
	return result, nil
}
