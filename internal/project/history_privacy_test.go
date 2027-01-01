package project

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoryPrivateDiagnostics(t *testing.T) {
	const secret = "SENTINEL_PERSONAL_DATA"
	file := filepath.Join(t.TempDir(), "private.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	if _, err := z.Create("../" + secret); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"1", "0"} {
		t.Setenv("GODEBUG", "zipinsecurepath="+mode)
		if _, err := readBundle(file); err == nil || strings.Contains(err.Error(), secret) {
			t.Error("accepted or echoed private entry")
		}
	}
	// Linux exposes open descriptors. Other platforms still exercise both ZIP modes.
	entries, _ := os.ReadDir("/proc/self/fd")
	for _, entry := range entries {
		if path, _ := os.Readlink("/proc/self/fd/" + entry.Name()); path == file {
			t.Error("rejected archive still open")
		}
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryPrivacy(t *testing.T) {
	const secret = "SENTINEL_TOKEN"
	const author = "private@example.invalid"
	const advisory = "CVE-2099-99999"
	const path = "/home/private/source.go"
	const stamp = "2026-01-01T00:00:00.000Z"
	revision := strings.Repeat("b", 40)
	rows := bundleRecords{
		Automated: []bundleAutomated{{UID: strings.Repeat("1", 32), Revision: revision, RecordedAt: stamp,
			Requirement: secret, Criterion: author, Selector: path, Profile: secret, Result: "FAILED", EvidenceType: "unclassified", EvidenceOrigin: "unknown",
			Scan: &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "high", Packages: 1, Violations: 1, Findings: []ScanFinding{{Package: secret, Version: "1", Advisory: advisory, Severity: "critical"}}}}},
		Manual: []bundleManual{{UID: strings.Repeat("2", 32), Revision: revision, RecordedAt: stamp, Requirement: secret, Criterion: path,
			ContextHash: strings.Repeat("a", 64), Author: author, Description: "console output " + secret, Result: "PASSED"}},
	}
	shared, err := rows.sharedOutcomes("project", revision)
	if err != nil || len(shared) != 2 || shared[0].Result != "FAILED" || !shared[1].Manual {
		t.Fatal("missing outcomes", err)
	}
	other, err := rows.sharedOutcomes("other", revision)
	if err != nil || other[0].ID == shared[0].ID {
		t.Fatal("linked projects")
	}
	approval := historySummaryApproval{"project", revision, publicHistoryCounts{Passed: 1, Failed: 1}}
	public, err := rows.publicSummary("project", revision, &approval)
	if err != nil || public != approval.counts {
		t.Fatal("wrong summary")
	}
	for _, v := range []any{shared, public} {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{author, secret, advisory, path, stamp, revision, rows.Automated[0].UID, "console output"} {
			if strings.Contains(string(data), marker) {
				t.Error("private data disclosed")
			}
		}
	}
	b, _ := json.Marshal(public)
	if string(b) != `{"passed":1,"failed":1,"skipped":0,"timeout":0,"errors":0}` {
		t.Fatal("unexpected public fields")
	}
	for _, bad := range []*historySummaryApproval{nil, {}, {"other", revision, approval.counts}, {"project", "wrong", approval.counts}, {"project", revision, publicHistoryCounts{Passed: 2}}} {
		if got, err := rows.publicSummary("project", revision, bad); err == nil || got != (publicHistoryCounts{}) {
			t.Error("unapproved summary")
		}
	}
	if rows.Manual[0].Author != author || rows.Automated[0].Scan.Findings[0].Advisory != advisory {
		t.Fatal("private evidence changed")
	}
	rows.Manual[0].Result = secret
	if got, err := rows.sharedOutcomes("project", revision); err == nil || got != nil || strings.Contains(err.Error(), secret) {
		t.Fatal("invalid result disclosed")
	}
}

func TestHistoryArtifactPolicy(t *testing.T) {
	data := []byte("SENTINEL_PRIVATE_OUTPUT")
	ref := sharedArtifact{"reports/check.txt", objectID("p", "artifact", 1, data), len(data)}
	p := historyArtifactPolicy{"p", map[sharedArtifact]bool{ref: true}}
	got, err := p.reference("p", `reports\check.txt`, data)
	if err != nil || got != ref {
		t.Fatal("normalization failed", err)
	}
	encoded, _ := json.Marshal(got)
	if strings.Contains(string(encoded), string(data)) {
		t.Fatal("artifact bytes disclosed")
	}
	deny := func(policy historyArtifactPolicy, project, name string, content []byte) {
		t.Helper()
		if got, err := policy.reference(project, name, content); err != errHistoryDisclosure || got != (sharedArtifact{}) {
			t.Error("unapproved reference")
		}
	}
	deny(historyArtifactPolicy{}, "p", ref.Path, data)
	deny(p, "other", ref.Path, data)
	deny(p, "p", "reports/other.txt", data)
	deny(p, "p", ref.Path, []byte(strings.Repeat("x", len(data))))
	bad := ref
	bad.Size++
	deny(historyArtifactPolicy{"p", map[sharedArtifact]bool{bad: true}}, "p", ref.Path, data)
	for _, name := range []string{"", "../secret", "/home/name", "C:/Users/name", "//host/share", "a/../b", "a/./b", "a//b", "a/", "a\x00b", "a\nb", "a.", "a%2fb", "a:b"} {
		bad := ref
		bad.Path = name
		deny(historyArtifactPolicy{"p", map[sharedArtifact]bool{bad: true}}, "p", name, data)
	}
}
