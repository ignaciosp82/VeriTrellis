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

func showDiff(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt diff", flag.ContinueOnError)
	flags.SetOutput(out)
	base := flags.String("base", "", "base revision")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		return errors.New("use vt diff [--base <revision>] [--format text|json]")
	}
	report, err := project.CompareRevisions(ctx, root, *base)
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	}
	return printDiff(out, report)
}

func printDiff(out io.Writer, report project.RevisionDiff) error {
	var text strings.Builder
	fmt.Fprintf(&text, "Base: %s\nHead: %s\n", report.Base, report.Head)
	for _, removal := range report.Removed {
		fmt.Fprintln(&text, removal)
	}
	for _, file := range report.Files {
		fmt.Fprintf(&text, "Changed file: %s %s\n", file.Change, file.Path)
	}
	for _, path := range report.Unknown {
		fmt.Fprintln(&text, "Unknown impact:", path)
	}
	for _, id := range report.Affected {
		fmt.Fprintln(&text, "Potentially affected:", id)
	}
	for _, check := range report.Checks {
		fmt.Fprintf(&text, "%s %s / %s %s", check.State, check.Requirement, check.Criterion, check.Selector)
		if check.Profile != "" {
			fmt.Fprintf(&text, " [%s]", check.Profile)
		}
		if check.BaseEvidence != 0 || check.HeadEvidence != 0 {
			fmt.Fprintf(&text, " (base evidence %d, head evidence %d)", check.BaseEvidence, check.HeadEvidence)
		}
		if check.Reason != "" {
			fmt.Fprintf(&text, ": %s", check.Reason)
		}
		fmt.Fprintln(&text)
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func verifyChanged(ctx context.Context, root, base, approval string, dryRun bool, format string, out io.Writer) error {
	report, err := project.CompareRevisions(ctx, root, base)
	if err != nil {
		return err
	}
	const blocked = "BLOCKED: an affected verification profile cannot be prepared"
	for _, check := range report.Checks {
		if check.Affected && check.State == "BLOCKED" {
			if format == "json" {
				if err := writeVerificationPreview(out, report.Plans, &report, "", blocked); err != nil {
					return err
				}
			} else if err := printDiff(out, report); err != nil {
				return err
			}
			return errors.New(blocked)
		}
	}
	if format == "json" {
		var digest string
		if len(report.Plans) != 0 {
			digest = report.Approval()
		}
		return writeVerificationPreview(out, report.Plans, &report, digest, "")
	}
	if err := printDiff(out, report); err != nil {
		return err
	}
	if len(report.Plans) == 0 {
		_, err := fmt.Fprintln(out, "No runnable checks selected from explicit links.")
		return err
	}
	if dryRun {
		for _, plan := range report.Plans {
			if _, err := fmt.Fprintf(out, "Selected: %s / %s [%s]\nCommand: %q\nTimeout: %d seconds\n",
				plan.Requirement, plan.Criterion, plan.Profile, plan.DisplayCommand(), plan.TimeoutSeconds); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintln(out, "Approval:", report.Approval())
		return err
	}
	if approval == "" || approval != report.Approval() {
		return errors.New("BLOCKED: approval does not match the changed-check batch; run with --dry-run first")
	}
	var incomplete bool
	for _, plan := range report.Plans {
		result, err := project.ExecuteVerification(ctx, plan, plan.Approval)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Result: %s %s / %s [%s], evidence %d\n",
			result.Outcome, plan.Requirement, plan.Criterion, plan.Profile, result.ID); err != nil {
			return err
		}
		incomplete = incomplete || result.Outcome != "PASSED"
	}
	updated, err := project.CompareRevisions(ctx, root, report.Base)
	if err != nil {
		return err
	}
	if err := printDiff(out, updated); err != nil {
		return err
	}
	if incomplete {
		return errors.New("one or more changed checks did not pass")
	}
	return nil
}
