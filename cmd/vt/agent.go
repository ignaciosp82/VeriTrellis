package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"veritrellis/internal/project"
)

func integrate(root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt integrate", flag.ContinueOnError)
	flags.SetOutput(out)
	agent := flags.String("agent", "", "coding agent: claude-code, codex or opencode")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *agent == "" {
		return errors.New("use vt integrate --agent claude-code|codex|opencode")
	}
	path, err := project.InstallAgentSkill(root, *agent)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Skill available at:", path)
	return err
}

func showRequirement(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt requirement", flag.ContinueOnError)
	flags.SetOutput(out)
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || (*format != "text" && *format != "json") {
		return errors.New("use vt requirement [--format text|json] <id>")
	}
	details, err := project.InspectRequirement(ctx, root, flags.Arg(0))
	if err != nil {
		return err
	}
	if *format == "json" {
		return json.NewEncoder(out).Encode(details)
	}
	return printDetails(out, details)
}

type previewCheck struct {
	Project        string   `json:"project"`
	Revision       string   `json:"revision"`
	Requirement    string   `json:"requirement"`
	Criterion      string   `json:"criterion"`
	Profile        string   `json:"profile"`
	Selector       string   `json:"selector"`
	Command        []string `json:"command"`
	ResultFormat   string   `json:"result_format"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	Execution      string   `json:"execution"`
	Impact         string   `json:"impact,omitempty"`
	ImpactPath     []string `json:"impact_path,omitempty"`
}

func executionDescription(plan project.VerificationPlan) string {
	if plan.Docker != nil {
		return "isolated Docker container without network or host mounts"
	}
	return "trusted local process with network access"
}

func writeVerificationPreview(out io.Writer, plans []project.VerificationPlan, comparison *project.RevisionDiff, approval, blocked string) error {
	preview := struct {
		Checks     []previewCheck        `json:"checks"`
		Comparison *project.RevisionDiff `json:"comparison,omitempty"`
		Approval   string                `json:"approval,omitempty"`
		Blocked    string                `json:"blocked,omitempty"`
	}{
		Checks: previewChecks(plans), Comparison: comparison, Approval: approval, Blocked: blocked,
	}
	if comparison != nil && comparison.ImpactGraph != "" {
		for i := range preview.Checks {
			preview.Checks[i].Impact = "explicit"
			if path := comparison.PlanImpact(i); path != nil {
				preview.Checks[i].Impact, preview.Checks[i].ImpactPath = "inferred", path
			}
		}
	}
	return json.NewEncoder(out).Encode(preview)
}

func previewChecks(plans []project.VerificationPlan) []previewCheck {
	checks := make([]previewCheck, 0, len(plans))
	for _, plan := range plans {
		checks = append(checks, previewCheck{
			Project: plan.Root, Revision: plan.Revision, Requirement: plan.Requirement, Criterion: plan.Criterion,
			Profile: plan.Profile, Selector: plan.Selector, Command: plan.DisplayCommand(),
			ResultFormat: plan.ResultFormat, TimeoutSeconds: plan.TimeoutSeconds, Execution: executionDescription(plan),
		})
	}
	return checks
}
