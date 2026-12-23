package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"veritrellis/internal/project"
)

func verifyAll(ctx context.Context, root, approval string, dryRun, isolated bool, format string, out io.Writer) error {
	batch, err := project.PrepareAllVerification(ctx, root)
	if err != nil {
		return err
	}
	if !isolated {
		project.GroupGoChecks(batch.Plans)
	}
	if dryRun {
		if err := printBatchPreview(out, batch, format); err != nil {
			return err
		}
		if len(batch.Blocked) != 0 {
			return errors.New("BLOCKED: a configured check cannot be prepared")
		}
		return nil
	}
	if digest := batch.Approval(); digest == "" || approval != digest {
		return errors.New("BLOCKED: approval does not match the full batch; run with --dry-run first")
	}
	failed := 0
	shared := project.NewSharedRuns(batch.Plans)
	for _, plan := range batch.Plans {
		result, err := shared.Execute(ctx, plan, plan.Approval)
		if err != nil {
			return fmt.Errorf("%s / %s [%s]: %w", plan.Requirement, plan.Criterion, plan.Profile, err)
		}
		if err := printCheckResult(out, plan.Requirement, plan.Criterion, plan.Profile, result.Outcome, result.FailureKind, result.ID); err != nil {
			return err
		}
		if err := writeFindings(out, result, "  "); err != nil {
			return err
		}
		if result.Outcome != "PASSED" {
			failed++
		}
	}
	if _, err := fmt.Fprintln(out, sharedRunSummary(shared, len(batch.Plans))); err != nil {
		return err
	}
	if failed != 0 {
		return fmt.Errorf("%d of %d configured checks did not pass", failed, len(batch.Plans))
	}
	return nil
}

func printBatchPreview(out io.Writer, batch project.VerificationBatch, format string) error {
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			Revision string               `json:"revision"`
			Checks   []previewCheck       `json:"checks"`
			Excluded []project.BatchCheck `json:"excluded"`
			Blocked  []project.BatchCheck `json:"blocked"`
			Approval string               `json:"approval,omitempty"`
		}{batch.Revision, previewChecks(batch.Plans), batch.Excluded, batch.Blocked, batch.Approval()})
	}
	if _, err := fmt.Fprintln(out, "Commit:", batch.Revision); err != nil {
		return err
	}
	if err := printSelectedChecks(out, batch.Plans); err != nil {
		return err
	}
	for _, group := range []struct {
		label string
		items []project.BatchCheck
	}{
		{"Excluded", batch.Excluded}, {"Blocked", batch.Blocked},
	} {
		for _, check := range group.items {
			if _, err := fmt.Fprintf(out, "%s: %s / %s %s %s: %s\n", group.label, check.Requirement, check.Criterion, check.Selector, check.Profile, check.Reason); err != nil {
				return err
			}
		}
	}
	if approval := batch.Approval(); approval != "" {
		_, err := fmt.Fprintln(out, "Approval:", approval)
		return err
	}
	return nil
}

func displaySelector(selector string) string {
	for _, r := range selector {
		if !strconv.IsPrint(r) {
			return strconv.Quote(selector)
		}
	}
	return selector
}

func printSelectedChecks(out io.Writer, plans []project.VerificationPlan) error {
	for _, plan := range plans {
		if err := printGoGroup(out, plan); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Selected: %s / %s [%s]\nCommand: %q\nTest: %s\nTimeout: %d seconds\nExecution: %s\n",
			plan.Requirement, plan.Criterion, plan.Profile, plan.DisplayCommand(), displaySelector(plan.Selector), plan.TimeoutSeconds, executionDescription(plan)); err != nil {
			return err
		}
	}
	return nil
}

func printGoGroup(out io.Writer, plan project.VerificationPlan) error {
	if selectors := plan.GoSelectors(); len(selectors) > 0 {
		_, err := fmt.Fprintf(out, "Go group: %q\n", selectors)
		return err
	}
	return nil
}

func printCheckResult(out io.Writer, requirement, criterion, profile, outcome, failureKind string, evidence int64) error {
	_, err := fmt.Fprintf(out, "Result: %s %s / %s [%s], evidence %d\n",
		project.ResultLabel(outcome, failureKind), requirement, criterion, profile, evidence)
	return err
}

func sharedRunSummary(shared *project.SharedRuns, checks int) string {
	return fmt.Sprintf("Ran %s for %s.", plural(shared.Runs(), "distinct check command"), plural(checks, "check"))
}

// writeFindings prints the dependency scan or mutation report behind a result,
// indented by prefix.
func writeFindings(out io.Writer, result project.VerificationResult, prefix string) error {
	lines := append(project.ScanLines(result.Scan), project.MutationLines(result.Mutation)...)
	for i, line := range lines {
		if i > 0 {
			line = "  " + line
		}
		if _, err := fmt.Fprintln(out, prefix+line); err != nil {
			return err
		}
	}
	return nil
}

// plural formats a count with an English noun that takes a plain s in the plural.
func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
