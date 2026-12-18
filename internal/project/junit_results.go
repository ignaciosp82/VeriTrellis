package project

import (
	"archive/tar"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// JUnit XML reports are written by the project's own test tool into a
// directory that vt creates for each execution. Commands refer to it with the
// {report_dir} placeholder or the VT_JUNIT_REPORT_DIR environment variable.
const (
	junitReportPlaceholder = "{report_dir}"
	junitReportVariable    = "VT_JUNIT_REPORT_DIR"
	junitDockerReportDir   = "/tmp/vt-junit"
	junitReportLimit       = 16 << 20
	junitReportFiles       = 128
)

// The Docker bootstrap sends the command's own output to stderr and then
// streams the report directory to stdout as a tar archive.
const junitDockerBootstrap = `tar -xf - -C /work || exit 124; mkdir -p ` + junitDockerReportDir +
	` || exit 124; "$@" >&2; code=$?; tar -cf - -C ` + junitDockerReportDir + ` . || exit 124; exit $code`

func validateJUnitProfile(profile verificationProfile) error {
	if !strings.Contains(profile.Selector, "::") || strings.HasSuffix(profile.Selector, "::") {
		return errors.New("JUnit XML selectors must use classname::name as written in the report, for example com.example.CartTest::appliesDiscount")
	}
	return nil
}

func junitCommand(command []string, reportDir string) []string {
	resolved := make([]string, len(command))
	for i, arg := range command {
		resolved[i] = strings.ReplaceAll(arg, junitReportPlaceholder, reportDir)
	}
	return resolved
}

type junitReport struct {
	name string
	data []byte
}

// readJUnitDirectory collects the top-level XML files written by a local run.
func readJUnitDirectory(dir string) ([]junitReport, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var reports []junitReport
	total := 0
	for _, entry := range entries {
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".xml") {
			continue
		}
		info, err := os.Lstat(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("JUnit XML reports must be regular files")
		}
		if len(reports) == junitReportFiles {
			return nil, errors.New("too many JUnit XML reports")
		}
		file, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(file, junitReportLimit+1-int64(total)))
		file.Close()
		if err != nil {
			return nil, err
		}
		total += len(data)
		if total > junitReportLimit {
			return nil, errors.New("JUnit XML reports exceed 16 MiB")
		}
		reports = append(reports, junitReport{entry.Name(), data})
	}
	return reports, nil
}

// readJUnitArchive collects the top-level XML files from the tar stream that
// the Docker bootstrap writes to stdout.
func readJUnitArchive(data []byte) ([]junitReport, error) {
	reader := tar.NewReader(bytes.NewReader(data))
	var reports []junitReport
	total := 0
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return reports, nil
		}
		if err != nil {
			return nil, err
		}
		name := path.Clean(strings.TrimPrefix(header.Name, "./"))
		if name == "." || strings.Contains(name, "/") || !strings.EqualFold(path.Ext(name), ".xml") {
			continue
		}
		if header.Typeflag != tar.TypeReg {
			return nil, errors.New("JUnit XML reports must be regular files")
		}
		if len(reports) == junitReportFiles {
			return nil, errors.New("too many JUnit XML reports")
		}
		content, err := io.ReadAll(io.LimitReader(reader, junitReportLimit+1-int64(total)))
		if err != nil {
			return nil, err
		}
		total += len(content)
		if total > junitReportLimit {
			return nil, errors.New("JUnit XML reports exceed 16 MiB")
		}
		reports = append(reports, junitReport{name, content})
	}
}

type junitCase struct {
	failed, errored, skipped, flaky bool
}

// Failure kinds name the report element behind a FAILED JUnit case.
const (
	failureKindFailure = "failure"
	failureKindError   = "error"
)

// validFailureKind accepts an empty kind for any result and a JUnit element
// name only for a FAILED result.
func validFailureKind(result, kind string) bool {
	return kind == "" || result == "FAILED" && (kind == failureKindFailure || kind == failureKindError)
}

// ResultLabel shows a result with the JUnit element that failed it, such as
// "FAILED (error)". Results without a recorded element are shown unchanged.
func ResultLabel(result, failureKind string) string {
	if failureKind == "" {
		return result
	}
	return result + " (" + failureKind + ")"
}

// junitOutcome normalizes the selected test case from every report file.
// The selector must equal classname + "::" + name for exactly one case.
// For a FAILED case it also returns the element that failed it: "failure"
// when the report has a failure element, otherwise "error".
func junitOutcome(reports []junitReport, selector string, exitCode int) (string, string) {
	var matches []junitCase
	for _, report := range reports {
		cases, err := parseJUnitReport(report.data, selector)
		if err != nil {
			return "ERROR", ""
		}
		matches = append(matches, cases...)
	}
	if len(matches) != 1 {
		return "ERROR", ""
	}
	match := matches[0]
	switch {
	case match.failed || match.errored:
		if match.skipped || exitCode == 0 {
			return "ERROR", ""
		}
		if match.failed {
			return "FAILED", failureKindFailure
		}
		return "FAILED", failureKindError
	case match.flaky:
		return "ERROR", ""
	case match.skipped:
		if exitCode != 0 {
			return "ERROR", ""
		}
		return "SKIPPED", ""
	case exitCode == 0:
		return "PASSED", ""
	default:
		return "ERROR", ""
	}
}

func parseJUnitReport(data []byte, selector string) ([]junitCase, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	var (
		matches []junitCase
		stack   []string
		current *junitCase
		depth   int
		root    bool
	)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.Directive:
			return nil, errors.New("JUnit XML reports must not declare a DTD")
		case xml.StartElement:
			name := token.Name.Local
			if len(stack) == 0 {
				if root || name != "testsuites" && name != "testsuite" {
					return nil, errors.New("JUnit XML reports start with testsuites or testsuite")
				}
				root = true
			}
			stack = append(stack, name)
			if current != nil && len(stack) == depth+1 {
				switch name {
				case "failure":
					current.failed = true
				case "error":
					current.errored = true
				case "skipped":
					current.skipped = true
				case "flakyFailure", "flakyError":
					current.flaky = true
				}
			}
			if name == "testcase" && current == nil && insideSuite(stack[:len(stack)-1]) {
				var classname, testname string
				for _, attr := range token.Attr {
					switch attr.Name.Local {
					case "classname":
						classname = strings.TrimSpace(attr.Value)
					case "name":
						testname = strings.TrimSpace(attr.Value)
					}
				}
				if classname+"::"+testname == selector {
					current, depth = &junitCase{}, len(stack)
				}
			}
		case xml.EndElement:
			if current != nil && len(stack) == depth {
				matches = append(matches, *current)
				current = nil
			}
			stack = stack[:len(stack)-1]
		}
	}
	if !root {
		return nil, errors.New("empty JUnit XML report")
	}
	return matches, nil
}

func insideSuite(stack []string) bool {
	if len(stack) == 0 {
		return false
	}
	for _, name := range stack {
		if name != "testsuites" && name != "testsuite" {
			return false
		}
	}
	return true
}
