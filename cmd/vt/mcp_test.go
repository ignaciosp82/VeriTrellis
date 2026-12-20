package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

func TestMCPServerSubprocess(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "--" {
		return
	}
	err := run(context.Background(), []string{"mcp", "serve", "--project", os.Args[len(os.Args)-1]}, os.Getwd, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func checkMCP(t *testing.T, root, executable, statusJSON string, evidenceID int64) {
	t.Helper()
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{Name: "vt-integration-test", Version: "1"}, nil)
	command := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", root)
	command.Dir = filepath.Dir(root)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.InputSchema == nil {
			t.Fatalf("tool lacks a read-only annotation or input schema: %+v", tool)
		}
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"get_affected_requirements", "get_flaky_checks", "get_latest_evidence", "get_project_status",
		"get_requirement_coverage", "get_requirement_details", "get_verification_trend", "list_failed_verifications", "list_requirements"}) {
		t.Fatalf("unexpected tools: %v", names)
	}
	call := func(name string, args map[string]any, out any) {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || result.IsError || result.StructuredContent == nil {
			t.Fatalf("%s: %v, %+v", name, err, result)
		}
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatalf("invalid structured result for %s: %v", name, err)
		}
	}

	var expected, actual project.Status
	if err := json.Unmarshal([]byte(statusJSON), &expected); err != nil {
		t.Fatal(err)
	}
	call("get_project_status", nil, &actual)
	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("CLI and MCP status differ: %+v vs %+v", expected, actual)
	}
	var filtered struct {
		Requirements []project.RequirementStatus `json:"requirements"`
	}
	call("list_requirements", map[string]any{"state": "FAILED"}, &filtered)
	if len(filtered.Requirements) != 1 || filtered.Requirements[0].ID != "REQ-001" {
		t.Fatalf("unexpected filtered requirements: %+v", filtered)
	}
	var summary project.Status
	call("get_project_status", map[string]any{"summary": true}, &summary)
	if !reflect.DeepEqual(summary.RequirementCounts, expected.RequirementCounts) || !reflect.DeepEqual(summary.CriterionCounts, expected.CriterionCounts) ||
		len(summary.Requirements) != len(expected.Requirements) || summary.Requirements[0].Criteria != nil || summary.Requirements[0].State != expected.Requirements[0].State {
		t.Fatalf("summary differs from CLI status: %+v", summary)
	}
	var page struct {
		Revision     string                      `json:"revision"`
		Total        int                         `json:"total"`
		Requirements []project.RequirementStatus `json:"requirements"`
		NextCursor   string                      `json:"next_cursor"`
	}
	call("list_requirements", map[string]any{"limit": 1, "summary": true}, &page)
	if page.Total != len(expected.Requirements) || len(page.Requirements) != 1 || page.Requirements[0].Criteria != nil || page.Revision != expected.Revision ||
		(page.Total > 1) != (page.NextCursor != "") {
		t.Fatalf("unexpected requirement page: %+v", page)
	}
	var details project.RequirementDetails
	call("get_requirement_details", map[string]any{"id": "REQ-001"}, &details)
	if len(details.Criteria) != 3 || len(details.Criteria[0].Tests) != 1 || details.Criteria[0].Tests[0].Selector != "changed" {
		t.Fatalf("unexpected details: %+v", details)
	}
	var failures struct {
		Failures []struct {
			EvidenceID int64 `json:"evidence_id"`
		} `json:"failures"`
	}
	call("list_failed_verifications", nil, &failures)
	if len(failures.Failures) != 1 || failures.Failures[0].EvidenceID != evidenceID {
		t.Fatalf("unexpected failures: %+v", failures)
	}
	var coverage struct {
		Mapped  []string `json:"mapped_criteria"`
		Pending []string `json:"pending_criteria"`
	}
	call("get_requirement_coverage", map[string]any{"id": "REQ-001"}, &coverage)
	if !slices.Equal(coverage.Mapped, []string{"SC-001", "SC-002"}) || !slices.Equal(coverage.Pending, []string{"SC-002", "SC-003"}) {
		t.Fatalf("unexpected coverage: %+v", coverage)
	}
	var impact project.PathImpact
	call("get_affected_requirements", map[string]any{"paths": []string{"behavior.txt", "unknown.txt"}}, &impact)
	if !slices.Equal(impact.Requirements, []string{"REQ-001"}) || !slices.Equal(impact.Unknown, []string{"unknown.txt"}) {
		t.Fatalf("unexpected impact: %+v", impact)
	}
	var latest struct {
		Evidence []struct {
			Automated project.HistoricalEvidence `json:"automated"`
		} `json:"evidence"`
	}
	call("get_latest_evidence", map[string]any{"id": "REQ-001", "limit": 1}, &latest)
	if len(latest.Evidence) != 1 || latest.Evidence[0].Automated.ID != evidenceID {
		t.Fatalf("unexpected latest evidence: %+v", latest)
	}
	for _, invalid := range []mcp.CallToolParams{
		{Name: "verify_requirement", Arguments: map[string]any{"id": "REQ-001"}},
		{Name: "get_project_status", Arguments: map[string]any{"project": filepath.Dir(root)}},
		{Name: "get_requirement_details", Arguments: map[string]any{"id": 42}},
		{Name: "get_affected_requirements", Arguments: map[string]any{"paths": []string{"../outside.txt"}}},
		{Name: "list_requirements", Arguments: map[string]any{"limit": 500}},
		{Name: "list_requirements", Arguments: map[string]any{"cursor": "eyJ2IjoxLCJyIjoib3RoZXIiLCJvIjoxLCJoIjoieCJ9"}},
	} {
		result, err := session.CallTool(ctx, &invalid)
		if err == nil && !result.IsError {
			t.Fatalf("invalid call accepted: %+v", invalid)
		}
	}
	if after := readFile(t, database); before != after {
		t.Fatal("MCP changed the verification database")
	}
}

func TestMCPServerWithoutProject(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	uninitialized := t.TempDir()
	for _, tc := range []struct{ name, dir, project, message string }{
		{"missing", uninitialized, filepath.Join(uninitialized, "missing"), "no VeriTrellis project available"},
		{"uninitialized", uninitialized, uninitialized, "vt init"},
		{"working directory", uninitialized, "", "vt init"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			client := mcp.NewClient(&mcp.Implementation{Name: "vt-indexer-test", Version: "1"}, nil)
			command := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", tc.project)
			command.Dir = tc.dir
			session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			if info := session.InitializeResult().ServerInfo; info.Name != "veritrellis" || info.Version == "" || info.Version == "1.0.0" {
				t.Fatalf("unexpected server info: %+v", info)
			}
			tools, err := session.ListTools(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(tools.Tools) != 9 {
				t.Fatalf("expected 9 tools, got %d", len(tools.Tools))
			}
			for _, tool := range tools.Tools {
				hints := tool.Annotations
				if tool.Title == "" || hints == nil || !hints.ReadOnlyHint || !hints.IdempotentHint ||
					hints.DestructiveHint == nil || *hints.DestructiveHint || hints.OpenWorldHint == nil || *hints.OpenWorldHint {
					t.Fatalf("tool lacks a title or complete read-only hints: %+v", tool)
				}
			}
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_project_status", Arguments: map[string]any{}})
			if err != nil || !result.IsError || len(result.Content) == 0 {
				t.Fatalf("expected a tool error, got %v, %+v", err, result)
			}
			if text, ok := result.Content[0].(*mcp.TextContent); !ok || !strings.Contains(text.Text, tc.message) {
				t.Fatalf("unexpected error content: %+v", result.Content[0])
			}
		})
	}
}
