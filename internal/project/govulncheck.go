package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"
)

// GoScan describes the advisory snapshot and the module inventory from the SBOM.
type GoScan struct {
	Module    string            `json:"module"`
	Version   string            `json:"scanner_version"`
	Database  string            `json:"database"`
	Modified  time.Time         `json:"db_last_modified"`
	Modules   map[string]string `json:"modules"`
	NotCalled []string          `json:"not_called"`
}

func isScanner(format string) bool { return format == "govulncheck" || format == "osv-scanner" }

func validModule(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.HasPrefix(name, "../") && !path.IsAbs(name) && path.Clean(name) == name && !strings.ContainsAny(name, " \\:\t\r\n@")
}

func goScanOutcome(module string, result VerificationResult, output goTestOutput, diagnostics stderrTail) (string, *ScanSummary) {
	fail := func(state, reason string) (string, *ScanSummary) {
		return state, &ScanSummary{Scanner: "govulncheck", Findings: []ScanFinding{}, Error: reason}
	}
	switch {
	case result.Outcome == "TIMEOUT":
		return fail("TIMEOUT", "govulncheck timed out")
	case result.ExitCode == nil:
		return fail("ERROR", "govulncheck did not start or exit normally")
	case *result.ExitCode != 0:
		reason := fmt.Sprintf("govulncheck exited %d", *result.ExitCode)
		if line := diagnostics.lastLine(); line != "" {
			reason += ": " + line
		}
		return fail("ERROR", reason)
	case output.truncated:
		return fail("ERROR", "govulncheck output exceeded the size limit")
	}
	scan, err := normalizeGoScan(module, output.data.Bytes())
	if err != nil {
		return fail("ERROR", "govulncheck: "+err.Error())
	}
	if scan.Violations > 0 {
		return "FAILED", scan
	}
	return "PASSED", scan
}

type goFrame struct{ Module, Version, Package, Receiver, Function string }

func (f goFrame) symbol() string {
	if f.Package == "" || f.Function == "" {
		return ""
	}
	if f.Receiver != "" {
		return f.Package + "." + strings.TrimPrefix(f.Receiver, "*") + "." + f.Function
	}
	return f.Package + "." + f.Function
}

type goFinding struct {
	OSV   string
	Fixed string `json:"fixed_version"`
	Trace []goFrame
}

func normalizeGoScan(module string, data []byte) (*ScanSummary, error) {
	var config struct {
		Name     string `json:"scanner_name"`
		Version  string `json:"scanner_version"`
		Mode     string `json:"scan_mode"`
		Level    string `json:"scan_level"`
		DB       string
		Modified time.Time `json:"db_last_modified"`
	}
	var sbom struct {
		Roots   []string
		Modules []struct{ Path, Version string }
	}
	advisories := map[string]bool{}
	var findings []goFinding
	decoder := json.NewDecoder(bytes.NewReader(data))
	seenConfig, seenSBOM := false, false
	for {
		var msg map[string]json.RawMessage
		err := decoder.Decode(&msg)
		if err == io.EOF {
			break
		}
		if err != nil || len(msg) != 1 {
			return nil, errors.New("invalid JSON stream")
		}
		for key, raw := range msg {
			switch key {
			case "config":
				if seenConfig || json.Unmarshal(raw, &config) != nil || config.Name != "govulncheck" || config.Version == "" || config.Mode != "source" || config.Level != "symbol" || config.DB == "" || config.Modified.IsZero() {
					return nil, errors.New("expected one source/symbol configuration with scanner and database versions")
				}
				seenConfig = true
			case "SBOM":
				if seenSBOM || json.Unmarshal(raw, &sbom) != nil || len(sbom.Roots) == 0 {
					return nil, errors.New("invalid SBOM")
				}
				seenSBOM = true
			case "osv":
				var a struct{ ID string }
				if json.Unmarshal(raw, &a) != nil || strings.TrimSpace(a.ID) == "" {
					return nil, errors.New("missing advisory ID")
				}
				advisories[a.ID] = true
			case "finding":
				var f goFinding
				if json.Unmarshal(raw, &f) != nil || len(f.Trace) == 0 {
					return nil, errors.New("invalid finding trace")
				}
				findings = append(findings, f)
			case "progress":
				var p struct{ Message string }
				if json.Unmarshal(raw, &p) != nil || p.Message == "" {
					return nil, errors.New("invalid progress message")
				}
			default:
				return nil, errors.New("unexpected scanner message")
			}
		}
	}
	if !seenConfig || !seenSBOM {
		return nil, errors.New("missing config or SBOM")
	}
	for _, root := range sbom.Roots {
		if root != module && !strings.HasPrefix(root, module+"/") {
			return nil, errors.New("SBOM root outside selected module")
		}
	}
	g := &GoScan{Module: module, Version: config.Version, Database: config.DB, Modified: config.Modified, Modules: map[string]string{}, NotCalled: []string{}}
	for _, m := range sbom.Modules {
		if _, ok := g.Modules[m.Path]; ok || m.Path == "" {
			return nil, errors.New("invalid or duplicate SBOM module")
		}
		g.Modules[m.Path] = m.Version
	}
	if _, ok := g.Modules[module]; !ok {
		return nil, errors.New("selected module missing from SBOM")
	}
	scan := &ScanSummary{Scanner: "govulncheck", Go: g, Packages: len(g.Modules), Findings: []ScanFinding{}}
	reached, called := map[string]bool{}, map[string]bool{}
	seen := map[[3]string]bool{}
	for _, f := range findings {
		v := f.Trace[0]
		if !advisories[f.OSV] || v.Version == "" || g.Modules[v.Module] != v.Version {
			return nil, errors.New("unknown advisory or module version")
		}
		reached[f.OSV] = true
		if v.Function == "" {
			if len(f.Trace) != 1 || v.Receiver != "" {
				return nil, errors.New("incomplete call trace")
			}
			continue
		}
		symbol, caller := v.symbol(), f.Trace[len(f.Trace)-1].symbol()
		if symbol == "" || caller == "" {
			return nil, errors.New("missing symbol or caller")
		}
		key := [3]string{f.OSV, v.Module, symbol}
		if seen[key] {
			continue
		}
		seen[key], called[f.OSV] = true, true
		scan.Findings = append(scan.Findings, ScanFinding{Package: v.Module, Version: v.Version, Advisory: f.OSV, Fixed: f.Fixed, Symbol: symbol, Caller: caller})
	}
	for id := range reached {
		if !called[id] {
			g.NotCalled = append(g.NotCalled, id)
		}
	}
	slices.Sort(g.NotCalled)
	scan.Violations = len(scan.Findings)
	return scan, nil
}

func validGoScan(s *ScanSummary, result string) bool {
	if s.MinimumSeverity != "" || s.Findings == nil || s.Violations != len(s.Findings) {
		return false
	}
	g := s.Go
	if result == "ERROR" || result == "TIMEOUT" {
		return g == nil && s.Error != "" && s.Packages == 0 && s.Violations == 0
	}
	if g == nil || s.Error != "" || g.Version == "" || g.Database == "" || g.Modified.IsZero() || s.Packages != len(g.Modules) || !validModule(g.Module) {
		return false
	}
	if _, ok := g.Modules[g.Module]; !ok {
		return false
	}
	uncalled := map[string]bool{}
	for _, id := range g.NotCalled {
		if id == "" || uncalled[id] {
			return false
		}
		uncalled[id] = true
	}
	seen := map[[3]string]bool{}
	for _, f := range s.Findings {
		key := [3]string{f.Advisory, f.Package, f.Symbol}
		if seen[key] || f.Severity != "" || f.Advisory == "" || uncalled[f.Advisory] || f.Symbol == "" || f.Caller == "" || f.Version == "" || g.Modules[f.Package] != f.Version {
			return false
		}
		seen[key] = true
	}
	return result == "PASSED" && s.Violations == 0 || result == "FAILED" && s.Violations > 0
}

func goScanLines(scan *ScanSummary) []string {
	g := scan.Go
	lines := []string{fmt.Sprintf("govulncheck %s: %s, %s, %s, database updated %s", g.Version, g.Module, plural(len(g.Modules), "module"), plural(scan.Violations, "called symbol"), g.Modified.Format(time.RFC3339))}
	for _, f := range scan.Findings {
		line := fmt.Sprintf("%s %s: %s, %s called from %s", f.Package, f.Version, f.Advisory, f.Symbol, f.Caller)
		if f.Fixed != "" {
			line += ", fixed in " + f.Fixed
		}
		lines = append(lines, line)
	}
	if len(g.NotCalled) > 0 {
		lines = append(lines, "Not called: "+strings.Join(g.NotCalled, ", "))
	}
	return lines
}
