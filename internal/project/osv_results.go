package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// OSV-Scanner writes its JSON report to stdout. vt keeps at most this much of it;
// a longer report is not trusted and gives ERROR.
const osvOutputLimit = 32 << 20

// SeverityLevels are the GitHub advisory severity labels, lowest first.
var SeverityLevels = []string{"low", "moderate", "high", "critical"}

const defaultMinimumSeverity = "low"

// ScanFinding is one advisory reported for one scanned package.
type ScanFinding struct {
	Package  string `json:"package"`
	Version  string `json:"version"`
	Advisory string `json:"advisory"`
	Severity string `json:"severity,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
	Caller   string `json:"caller,omitempty"`
	Fixed    string `json:"fixed_version,omitempty"`
}

// ScanSummary is the normalized dependency scan kept with the evidence. A
// scan that could not be judged has an Error and no findings.
type ScanSummary struct {
	Scanner         string        `json:"scanner"`
	MinimumSeverity string        `json:"minimum_severity,omitempty"`
	Go              *GoScan       `json:"go,omitempty"`
	Packages        int           `json:"packages"`
	Findings        []ScanFinding `json:"findings"`
	// Violations counts findings that violate the scanner policy.
	Violations int    `json:"violations"`
	Error      string `json:"error,omitempty"`
}

func severityRank(label string) int {
	return slices.Index(SeverityLevels, label)
}

func validateMinimumSeverity(label string) error {
	if label != "" && severityRank(label) < 0 {
		return fmt.Errorf("security.minimum_severity must be one of %s", strings.Join(SeverityLevels, ", "))
	}
	return nil
}

func validateOSVProfile(profile verificationProfile) error {
	selector := profile.Selector
	if selector == "" || strings.Contains(selector, `\`) || path.IsAbs(selector) || path.Clean(selector) != selector ||
		selector == "." || selector == ".." || strings.HasPrefix(selector, "../") {
		return errors.New("OSV-Scanner selectors must be the scanned lockfile's path relative to the project root, with forward slashes, for example web/package-lock.json")
	}
	return nil
}

// stderrTail keeps the end of a scanner's diagnostics, so an error can say why
// the scan stopped.
type stderrTail struct{ data []byte }

func (tail *stderrTail) Write(p []byte) (int, error) {
	tail.data = append(tail.data, p...)
	if extra := len(tail.data) - 4096; extra > 0 {
		tail.data = tail.data[extra:]
	}
	return len(p), nil
}

// lastLine returns the last nonempty line, at most 300 bytes long.
func (tail *stderrTail) lastLine() string {
	lines := strings.Split(strings.ReplaceAll(string(tail.data), "\r", ""), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			if len(line) > 300 {
				line = strings.ToValidUTF8(line[:300], "") + "…"
			}
			return line
		}
	}
	return ""
}

// osvOutcome normalizes an OSV-Scanner JSON report for the lockfile named by
// the selector. Only a coherent, complete report can pass or fail; anything
// else is ERROR with the reason kept in the summary.
func osvOutcome(output []byte, truncated bool, root, selector string, exitCode int, minimum, diagnostic string) (string, *ScanSummary) {
	scan, err := normalizeOSV(output, truncated, root, selector, exitCode, minimum)
	if err != nil {
		reason := err.Error()
		if exitCode != 0 && exitCode != 1 && diagnostic != "" {
			reason += ": " + diagnostic
		}
		return "ERROR", osvIncomplete(minimum, reason)
	}
	if scan.Violations > 0 {
		return "FAILED", scan
	}
	return "PASSED", scan
}

// osvIncomplete records why a scan has no report, such as an expired timeout.
func osvIncomplete(minimum, reason string) *ScanSummary {
	return &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: minimum, Findings: []ScanFinding{}, Error: reason}
}

// osvAdvisory is one advisory of a package. Optional metadata of an unexpected
// type is ignored.
type osvAdvisory struct {
	ID               string `json:"id"`
	Aliases          any    `json:"aliases"`
	DatabaseSpecific struct {
		Severity any `json:"severity"`
	} `json:"database_specific"`
}

func (advisory osvAdvisory) label() string {
	label, _ := advisory.DatabaseSpecific.Severity.(string)
	return strings.ToLower(label)
}

func (advisory osvAdvisory) names(id string) bool {
	aliases, _ := advisory.Aliases.([]any)
	return slices.Contains(aliases, any(id))
}

// severity returns the GitHub label of an advisory. The Go, Python and Rust
// databases publish none, so their advisories take the highest label of the
// aliases that the report lists for the same package.
func (advisory osvAdvisory) severity(reported []osvAdvisory) string {
	label := advisory.label()
	if severityRank(label) >= 0 {
		return label
	}
	for _, other := range reported {
		if (advisory.names(other.ID) || other.names(advisory.ID)) && severityRank(other.label()) > severityRank(label) {
			label = other.label()
		}
	}
	return label
}

func normalizeOSV(output []byte, truncated bool, root, selector string, exitCode int, minimum string) (*ScanSummary, error) {
	switch {
	case exitCode == 128:
		return nil, errors.New("osv-scanner exited 128: no packages found")
	case exitCode != 0 && exitCode != 1:
		return nil, fmt.Errorf("osv-scanner exited %d", exitCode)
	case truncated:
		return nil, errors.New("the scanner report exceeds 32 MiB")
	}
	var report struct {
		Results *[]struct {
			Source struct {
				Path string `json:"path"`
				Type string `json:"type"`
			} `json:"source"`
			Packages []struct {
				Package struct {
					Name    string `json:"name"`
					Version string `json:"version"`
				} `json:"package"`
				Vulnerabilities []osvAdvisory `json:"vulnerabilities"`
			} `json:"packages"`
		} `json:"results"`
	}
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, errors.New("the scanner did not write a JSON report; run it with --format json")
	}
	if report.Results == nil {
		return nil, errors.New("the scanner report has no results")
	}
	results := *report.Results
	if len(results) != 1 || !scannedPath(results[0].Source.Path, root, selector) || results[0].Source.Type != "lockfile" {
		return nil, fmt.Errorf("the report must cover exactly the lockfile %s", selector)
	}
	scan := &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: minimum, Findings: []ScanFinding{}}
	threshold := severityRank(minimum)
	for _, item := range results[0].Packages {
		name, version := item.Package.Name, item.Package.Version
		if strings.TrimSpace(name) == "" || strings.TrimSpace(version) == "" {
			return nil, errors.New("a scanned package has no name or version")
		}
		scan.Packages++
		for _, vulnerability := range item.Vulnerabilities {
			if strings.TrimSpace(vulnerability.ID) == "" {
				return nil, fmt.Errorf("a finding for %s %s has no advisory identifier", name, version)
			}
			label := vulnerability.severity(item.Vulnerabilities)
			if severityRank(label) < 0 {
				return nil, fmt.Errorf("%s has no GitHub advisory severity (low, moderate, high or critical)", vulnerability.ID)
			}
			scan.Findings = append(scan.Findings, ScanFinding{Package: name, Version: version, Advisory: vulnerability.ID, Severity: label})
			if severityRank(label) >= threshold {
				scan.Violations++
			}
		}
	}
	if scan.Packages == 0 {
		return nil, errors.New("the report lists no packages; run the scanner with --all-packages")
	}
	if (exitCode == 1) != (len(scan.Findings) > 0) {
		return nil, fmt.Errorf("exit code %d disagrees with %d findings", exitCode, len(scan.Findings))
	}
	return scan, nil
}

// scannedPath reports whether the scanner's absolute source path names the
// selected lockfile. Docker paths start at /work; Windows paths use backslashes.
func scannedPath(source, root, selector string) bool {
	source = strings.ReplaceAll(source, `\`, "/")
	root = strings.TrimSuffix(strings.ReplaceAll(root, `\`, "/"), "/")
	selector = strings.ReplaceAll(selector, `\`, "/")
	return source == selector || source == root+"/"+selector
}

// encodeScan returns the stored form of a scan summary: empty for evidence
// without a dependency scan.
func encodeScan(scan *ScanSummary) string {
	if scan == nil {
		return ""
	}
	data, err := json.Marshal(scan)
	if err != nil {
		panic(err) // ScanSummary only holds JSON-compatible values.
	}
	return string(data)
}

func decodeScan(stored string) (*ScanSummary, error) {
	if stored == "" {
		return nil, nil
	}
	var scan ScanSummary
	if err := json.Unmarshal([]byte(stored), &scan); err != nil {
		return nil, err
	}
	return &scan, nil
}

// validScan checks a scan summary received in an evidence bundle against the
// result it explains.
func validScan(scan *ScanSummary, result string) bool {
	if scan == nil {
		return true
	}
	if scan.Scanner == "govulncheck" {
		return validGoScan(scan, result)
	}
	if scan.Go != nil || scan.Scanner != "osv-scanner" || severityRank(scan.MinimumSeverity) < 0 || scan.Findings == nil || scan.Packages < 0 {
		return false
	}
	violations := 0
	for _, finding := range scan.Findings {
		if strings.TrimSpace(finding.Package) == "" || strings.TrimSpace(finding.Version) == "" ||
			strings.TrimSpace(finding.Advisory) == "" || finding.Symbol != "" || finding.Caller != "" || finding.Fixed != "" || severityRank(finding.Severity) < 0 {
			return false
		}
		if severityRank(finding.Severity) >= severityRank(scan.MinimumSeverity) {
			violations++
		}
	}
	if violations != scan.Violations {
		return false
	}
	switch result {
	case "PASSED":
		return scan.Error == "" && scan.Packages > 0 && violations == 0
	case "FAILED":
		return scan.Error == "" && scan.Packages > 0 && violations > 0
	case "ERROR", "TIMEOUT":
		return scan.Error != "" && len(scan.Findings) == 0
	}
	return false
}

// ScanLines describes a dependency scan for text output: a summary line, then
// one line per finding, those that violate the threshold first.
func ScanLines(scan *ScanSummary) []string {
	if scan == nil {
		return nil
	}
	if scan.Error != "" {
		return []string{"Scan error: " + scan.Error}
	}
	if scan.Go != nil {
		return goScanLines(scan)
	}
	lines := []string{fmt.Sprintf("Scan: %s, %s, %d at or above %s",
		plural(scan.Packages, "package"), plural(len(scan.Findings), "finding"), scan.Violations, scan.MinimumSeverity)}
	findings := slices.Clone(scan.Findings)
	slices.SortStableFunc(findings, func(a, b ScanFinding) int { return severityRank(b.Severity) - severityRank(a.Severity) })
	for _, finding := range findings {
		lines = append(lines, fmt.Sprintf("%s %s: %s (%s)", finding.Package, finding.Version, finding.Advisory, finding.Severity))
	}
	return lines
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
