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

type agentList []string

func (a *agentList) String() string { return strings.Join(*a, ",") }

func (a *agentList) Set(value string) error {
	*a = append(*a, value)
	return nil
}

func integrate(root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt integrate", flag.ContinueOnError)
	flags.SetOutput(out)
	var agents agentList
	flags.Var(&agents, "agent", "coding agent, repeatable (default agents): "+strings.Join(project.AgentNames(), ", "))
	force := flags.Bool("force", false, "replace skill files that have local edits")
	check := flags.Bool("check", false, "report whether the installed skill is current without writing")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("use vt integrate [--agent <name>]... [--force] [--check]")
	}
	results, err := project.InstallAgentSkill(root, agents, project.SkillOptions{Force: *force, Check: *check})
	for _, result := range results {
		skill := result.Path + "/SKILL.md"
		var line string
		switch result.State {
		case project.SkillInstalled, project.SkillCurrent:
			line = "Skill available at: " + skill
			if *check {
				line = "Skill current: " + skill
			}
		case project.SkillUpdated:
			line = "Skill updated at: " + skill
		case project.SkillReplaced:
			line = "Skill replaced local edits at: " + skill + " (" + strings.Join(result.Edited, ", ") + ")"
		case project.SkillMissing:
			line = "Skill missing: " + skill
		case project.SkillOutdated:
			line = "Skill outdated: " + skill
		case project.SkillEdited:
			line = "Skill edited locally: " + skill + " (" + strings.Join(result.Edited, ", ") + ")"
		}
		if _, writeErr := fmt.Fprintln(out, line); writeErr != nil {
			return writeErr
		}
	}
	if err != nil {
		return err
	}
	if *check {
		for _, result := range results {
			if result.State != project.SkillCurrent {
				return errors.New("the skill is not current: run vt integrate to install or update it")
			}
		}
		return nil
	}
	_, err = fmt.Fprintln(out, "Read-only MCP server for the agent: vt mcp serve --project <absolute project path>")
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
	GoGroup      []string `json:"go_group,omitempty"`
	Project      string   `json:"project"`
	Revision     string   `json:"revision"`
	Requirement  string   `json:"requirement"`
	Criterion    string   `json:"criterion"`
	Profile      string   `json:"profile"`
	Selector     string   `json:"selector"`
	Command      []string `json:"command"`
	ResultFormat string   `json:"result_format"`
	// MinimumSeverity is the dependency scan threshold of an osv-scanner check.
	MinimumSeverity string `json:"minimum_severity,omitempty"`
	// MinimumScore is the mutation score threshold of a mutation-json check.
	MinimumScore   int      `json:"minimum_score,omitempty"`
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
			GoGroup: plan.GoSelectors(),
			Project: plan.Root, Revision: plan.Revision, Requirement: plan.Requirement, Criterion: plan.Criterion,
			Profile: plan.Profile, Selector: plan.Selector, Command: plan.DisplayCommand(),
			ResultFormat: plan.ResultFormat, MinimumSeverity: plan.MinimumSeverity, MinimumScore: plan.MinimumScore, TimeoutSeconds: plan.TimeoutSeconds, Execution: executionDescription(plan),
		})
	}
	return checks
}
