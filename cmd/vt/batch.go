package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"veritrellis/internal/project"
)

func verifyAll(ctx context.Context, root, approval string, dryRun bool, format string, out io.Writer) error {
	if !dryRun {
		return errors.New("use vt verify --all --dry-run to preview the batch")
	}
	batch, err := project.PrepareAllVerification(ctx, root)
	if err != nil {
		return err
	}
	return printBatchPreview(out, batch, format)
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
	for _, plan := range batch.Plans {
		if _, err := fmt.Fprintf(out, "Selected: %s / %s [%s]\nCommand: %q\nTimeout: %d seconds\nExecution: %s\n",
			plan.Requirement, plan.Criterion, plan.Profile, plan.DisplayCommand(), plan.TimeoutSeconds, executionDescription(plan)); err != nil {
			return err
		}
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
