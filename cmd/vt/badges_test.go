package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestBadgeExport(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "badges")
	link, err := reportLink("https://example.org/revisions/abc/report.html")
	if err != nil {
		t.Fatal(err)
	}
	b := indicator("sample", "A & B", "<unknown>", greyBadge)
	if err := publishBadges(dest, "all", link, []badge{b}); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string { return readFile(t, filepath.Join(dest, name)) }
	var decoded badge
	if err := json.Unmarshal([]byte(read("sample.json")), &decoded); err != nil || decoded.Schema != 1 || decoded.Message != b.Message || decoded.Label != b.Label || decoded.Color != greyBadge {
		t.Fatal(decoded, err)
	}
	var svg struct {
		Label string `xml:"aria-label,attr"`
	}
	if err := xml.Unmarshal([]byte(read("sample.svg")), &svg); err != nil || svg.Label != b.Label+": "+b.Message {
		t.Fatal(svg, err)
	}
	md := read("README.md")
	if !strings.Contains(md, "(sample.svg)](<"+link+">)") {
		t.Fatal(md)
	}
	if err := publishBadges(dest, "svg", "", nil); err == nil || read("README.md") != md {
		t.Fatal("overwritten output")
	}
	for _, bad := range []string{"javascript:alert(1)", "//host", "https://user:pass@example.org", "x>\n<script>"} {
		if _, err := reportLink(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, format := range []string{"json", "svg"} {
		folder := filepath.Join(t.TempDir(), format)
		if err := publishBadges(folder, format, "", []badge{b}); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(folder)
		if err != nil || len(entries) != 2 || entries[1].Name() != "sample."+format {
			t.Fatal(entries, err)
		}
	}
}

func TestBadgeUncertainty(t *testing.T) {
	r := project.VerificationReport{Revision: "head"}
	for _, b := range verificationBadges(r, nil, false) {
		if b.Color != greyBadge || b.Message == "0" {
			t.Fatal(b)
		}
	}
	r.Requirements = []project.ReportRequirement{{ID: "one"}}
	r.Summary.RequirementStates = map[string]int{"VERIFIED": 1}
	r.Summary.AutomatedCriteria = 2
	r.Summary.ManualCriteria = 1
	r.Summary.CriterionStates = map[string]int{"VERIFIED": 3}
	r.Summary.DirectTestCriteria = 2
	badges := verificationBadges(r, nil, false)
	if badges[0].Message != "passing" || badges[2].Message != "3/3" || badges[3].Message != "66.7%" || badges[4].Message != "unavailable" {
		t.Fatal(badges)
	}
	r.ContextIssue = "dirty tree"
	for _, b := range verificationBadges(r, nil, false) {
		if b.Color != greyBadge {
			t.Fatal(b)
		}
	}
}

func TestSecurityBadge(t *testing.T) {
	for _, c := range []struct {
		scans          project.DependencyScanSummary
		known          bool
		message, color string
	}{
		{project.DependencyScanSummary{}, true, "unavailable", greyBadge},
		{project.DependencyScanSummary{Modules: 1, Compliant: 1}, true, "compliant", greenBadge},
		{project.DependencyScanSummary{Modules: 1, Incomplete: 1}, true, "incomplete", greyBadge},
		{project.DependencyScanSummary{Modules: 1, Violating: 1, Violations: 1}, true, "1 violation", redBadge},
		{project.DependencyScanSummary{Lockfiles: 1, Violating: 1, Violations: 2}, false, "unavailable", greyBadge},
		{project.DependencyScanSummary{Lockfiles: 2, Compliant: 1, Incomplete: 1}, true, "incomplete", greyBadge},
		{project.DependencyScanSummary{Lockfiles: 2, Incomplete: 1, Violating: 1, Violations: 1}, true, "1 violation", redBadge},
		{project.DependencyScanSummary{Lockfiles: 2, Violating: 2, Violations: 3}, true, "3 violations", redBadge},
		{project.DependencyScanSummary{Lockfiles: 2, Compliant: 2}, true, "compliant", greenBadge},
	} {
		if b := securityBadge(c.scans, c.known); b.Name != "security" || b.Message != c.message || b.Color != c.color {
			t.Fatal(c, b)
		}
	}
	// Badges without scan evidence keep a grey security indicator.
	badges := verificationBadges(project.VerificationReport{Revision: "head"}, nil, false)
	if last := badges[len(badges)-1]; last.Name != "security" || last.Message != "unavailable" {
		t.Fatal(badges)
	}
}
