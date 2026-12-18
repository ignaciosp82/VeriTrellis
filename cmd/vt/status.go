package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"veritrellis/internal/project"
)

func showStatus(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt status", flag.ContinueOnError)
	flags.SetOutput(out)
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		return errors.New("use vt status [--format text|json]")
	}
	status, err := project.ProjectStatus(ctx, root)
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(status)
	}
	var report strings.Builder
	if status.Revision != "" {
		fmt.Fprintln(&report, "Commit:", status.Revision)
	}
	if status.ContextIssue != "" {
		fmt.Fprintln(&report, "Verification context unavailable:", status.ContextIssue)
	}
	fmt.Fprintf(&report, "Requirements: %d (%d verified, %d partial, %d failed, %d need review)\n",
		len(status.Requirements), status.RequirementCounts["VERIFIED"], status.RequirementCounts["PARTIALLY_VERIFIED"],
		status.RequirementCounts["FAILED"], status.RequirementCounts["NEEDS_REVIEW"])
	fmt.Fprintf(&report, "Criteria: %d verified, %d failed, %d pending\n",
		status.CriterionCounts["VERIFIED"], status.CriterionCounts["FAILED"], status.CriterionCounts["PENDING"])
	for _, item := range status.Requirements {
		fmt.Fprintf(&report, "\n%s %s %s\n", item.State, item.ID, item.Title)
		for _, criterion := range item.Criteria {
			fmt.Fprintf(&report, "  %s %s %s\n", criterion.State, criterion.ID, criterion.Title)
			if criterion.Manual {
				if review := criterion.ManualReview; review != nil {
					fmt.Fprintf(&report, "    Manual review %d: %s (%s)\n", review.ID, review.Result, review.Author)
				} else {
					fmt.Fprintln(&report, "    Manual review pending")
				}
			}
			for _, check := range criterion.Checks {
				fmt.Fprintf(&report, "    %s %s", check.State, check.Selector)
				for _, evidence := range check.Evidence {
					imported := ""
					if evidence.ImportedFrom != "" {
						imported = ", imported from " + evidence.ImportedFrom
					}
					fmt.Fprintf(&report, " [%s: evidence %d, %s%s]", evidence.Profile, evidence.ID, project.ResultLabel(evidence.Result, evidence.FailureKind), imported)
				}
				fmt.Fprintln(&report)
			}
		}
	}
	_, err = io.WriteString(out, report.String())
	return err
}
