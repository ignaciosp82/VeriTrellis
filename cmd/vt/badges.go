package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"veritrellis/internal/project"
)

type badge struct {
	Name    string `json:"-"`
	Schema  int    `json:"schemaVersion"`
	Label   string `json:"label"`
	Message string `json:"message"`
	Color   string `json:"color"`
}

const (
	greenBadge = "2E8540"
	redBadge   = "C53030"
	greyBadge  = "64748B"
	blueBadge  = "1769AA"
)

func indicator(name, label, message, color string) badge {
	return badge{Name: name, Schema: 1, Label: label, Message: message, Color: color}
}

func verificationBadges(r project.VerificationReport, policy *project.GatePolicy, explicitBase bool) []badge {
	s := r.Summary
	requirements := len(r.Requirements)
	criteria := s.AutomatedCriteria + s.ManualCriteria
	known := r.ContextIssue == "" && r.Revision != ""
	status := indicator("verification", "verification", "unknown", greyBadge)
	if known && requirements > 0 {
		switch {
		case s.RequirementStates["FAILED"] > 0:
			status.Message, status.Color = "failing", redBadge
		case s.RequirementStates["VERIFIED"] == requirements:
			status.Message, status.Color = "passing", greenBadge
		default:
			status.Message = "incomplete"
		}
	}
	ratio := func(name, label string, states map[string]int, total int) badge {
		b := indicator(name, label, "unavailable", greyBadge)
		if known && total > 0 {
			b.Message = fmt.Sprintf("%d/%d", states["VERIFIED"], total)
			if states["FAILED"] > 0 {
				b.Color = redBadge
			} else if states["VERIFIED"] == total {
				b.Color = greenBadge
			}
		}
		return b
	}
	direct := indicator("direct-tests", "direct tests", "unavailable", greyBadge)
	if known && criteria > 0 {
		direct.Message = fmt.Sprintf("%.1f%%", 100*float64(s.DirectTestCriteria)/float64(criteria))
		direct.Color = blueBadge
	}
	regressions := indicator("regressions", "regressions", "unavailable", greyBadge)
	now := time.Now()
	if known && r.Comparison != nil {
		// Reuse the gate's completeness rules for a zero-regression claim.
		zero := 0
		var comparison project.GatePolicy
		comparison.Rules.Maximum = &zero
		if s.ConfirmedRegressions > 0 {
			regressions.Message, regressions.Color = strconv.Itoa(s.ConfirmedRegressions), redBadge
		} else if comparison.Evaluate(r, true, now).Result == "PASSED" {
			regressions.Message, regressions.Color = "0", greenBadge
		}
	}
	result := []badge{status, ratio("requirements", "requirements", s.RequirementStates, requirements),
		ratio("criteria", "acceptance criteria", s.CriterionStates, criteria), direct, regressions,
		securityBadge(s.DependencyScans, known), mutationBadge(s.MutationScores, known)}
	if policy != nil {
		decision := policy.Evaluate(r, explicitBase, now)
		color := map[string]string{"PASSED": greenBadge, "FAILED": redBadge, "INDETERMINATE": greyBadge}
		result = append(result, indicator("gate", "quality gate", strings.ToLower(decision.Result), color[decision.Result]))
	}
	return result
}

// securityBadge shows the current dependency scans. Green needs a current
// complete scan of every target with a scanner profile; any violation is red.
func securityBadge(scans project.DependencyScanSummary, known bool) badge {
	b := indicator("security", "security", "unavailable", greyBadge)
	switch {
	case !known || scans.Lockfiles+scans.Modules == 0:
	case scans.Violating > 0:
		b.Message, b.Color = strconv.Itoa(scans.Violations)+" violation", redBadge
		if scans.Violations != 1 {
			b.Message += "s"
		}
	case scans.Incomplete > 0:
		b.Message = "incomplete"
	default:
		b.Message, b.Color = "compliant", greenBadge
	}
	return b
}

// mutationBadge shows the mutation score of the current reports. Green needs a
// current complete report at or above the minimum for every mutated target; a
// report below it is red with the score of the judged targets.
func mutationBadge(scores project.MutationScoreSummary, known bool) badge {
	b := indicator("mutation", "mutation score", "unavailable", greyBadge)
	if !known || scores.Targets == 0 {
		return b
	}
	b.Message = "incomplete"
	if scores.Score == nil || scores.Failing == 0 && scores.Incomplete > 0 {
		return b
	}
	// Round down, so that a surviving mutant never shows as 100%.
	b.Message, b.Color = fmt.Sprintf("%.1f%%", math.Floor(*scores.Score*10)/10), greenBadge
	if scores.Failing > 0 {
		b.Color = redBadge
	}
	return b
}

func (b badge) svg() []byte {
	// Labels and values come from the fixed vocabulary above.
	left, right := len(b.Label)*7+16, len(b.Message)*7+16
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="22" role="img" aria-label="%s: %s">
 <rect width="100%%" height="22" rx="4" fill="#334155"/>
 <path fill="#%s" d="M%d 0h%dq4 0 4 4v14q0 4-4 4h-%dZ"/>
 <g fill="#fff" text-anchor="middle" font-family="Verdana, DejaVu Sans, sans-serif" font-size="11">
  <text x="%d" y="15">%s</text>
  <text x="%d" y="15">%s</text>
 </g>
</svg>
`, left+right, html.EscapeString(b.Label), html.EscapeString(b.Message), b.Color, left, right-4, right-4, left/2, html.EscapeString(b.Label), left+right/2, html.EscapeString(b.Message)))
}

func reportLink(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || strings.ContainsAny(raw, "<>\\\r\n\t") || strings.HasPrefix(raw, "//") ||
		(u.IsAbs() && (u.Scheme != "https" || u.Hostname() == "")) {
		return "", errors.New("use a relative report path or HTTPS URL without credentials")
	}
	return u.String(), nil
}

func publishBadges(dest, format, link string, items []badge) error {
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("badge destination already exists: %s", dest)
	} else if !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".vt-badges-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	write := func(name string, data []byte) error { return os.WriteFile(filepath.Join(stage, name), data, 0644) }
	var md bytes.Buffer
	for _, b := range items {
		ref := fmt.Sprintf("[%s](%s.json)", b.Label, b.Name)
		if format != "svg" {
			data, err := json.Marshal(b)
			if err != nil {
				return err
			}
			if err = write(b.Name+".json", append(data, '\n')); err != nil {
				return err
			}
		}
		if format != "json" {
			if err := write(b.Name+".svg", b.svg()); err != nil {
				return err
			}
			ref = fmt.Sprintf("![%s: %s](%s.svg)", b.Label, b.Message, b.Name)
			if link != "" {
				ref = "[" + ref + "](<" + link + ">)"
			}
		}
		fmt.Fprintln(&md, ref)
	}
	if link != "" {
		fmt.Fprintf(&md, "\n[Verification report](<%s>)\n", link)
	}
	if err := write("README.md", md.Bytes()); err != nil {
		return err
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return err
	}
	return os.Rename(stage, dest)
}

func showBadges(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt badges", flag.ContinueOnError)
	flags.SetOutput(out)
	output := flags.String("output", "", "new output directory")
	format := flags.String("format", "all", "svg, json or all")
	base := flags.String("base", "", "comparison revision")
	path := flags.String("policy", "", "optional gate policy")
	target := flags.String("report-url", "", "relative or HTTPS report link")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || strings.TrimSpace(*output) == "" || (*format != "all" && *format != "svg" && *format != "json") {
		return errors.New("use vt badges --output <directory> [--format svg|json|all] [--base <revision>] [--policy <file>] [--report-url <url>]")
	}
	link, err := reportLink(*target)
	if err != nil {
		return err
	}
	var policy *project.GatePolicy
	if *path != "" {
		f, err := os.Open(*path)
		if err != nil {
			return err
		}
		defer f.Close()
		parsed, err := project.ReadGatePolicy(f)
		if err != nil {
			return err
		}
		policy = &parsed
	}
	report, err := project.GenerateGateReport(ctx, root, *base)
	if err != nil {
		return err
	}
	dest := filepath.Clean(*output)
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(root, dest)
	}
	items := verificationBadges(report, policy, *base != "")
	if err := publishBadges(dest, *format, link, items); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Published %d badges in %s\n", len(items), dest)
	return err
}
