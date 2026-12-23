package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

// requestProject is a committed project with one passing and one failing check.
type requestProject struct {
	t          *testing.T
	root       string
	executable string
}

func newRequestProject(t *testing.T, settings string) requestProject {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := requestProject{t, t.TempDir(), executable}
	p.write("openspec/specs/orders/spec.md", "## Requirements\n\n### Requirement: ORD-001 Orders\n\n"+
		"#### Scenario: ORD-001-01 Accept\n\n#### Scenario: ORD-001-02 Refuse\n\n#### Scenario: ORD-001-03 Unmapped\n")
	p.write(".gitignore", ".veritrellis/\n")
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n"+
		"      - id: ORD-001-01\n        tests: [accept]\n      - id: ORD-001-02\n        tests: [refuse]\n")
	p.configure(settings)
	p.git("init", "--quiet")
	p.git("config", "core.autocrlf", "false")
	p.commit("Fixture")
	p.ok("init")
	p.ok("requirements", "import", "--apply")
	return p
}

func (p requestProject) configure(settings string) {
	profile := func(name, flag string) string {
		return fmt.Sprintf("\n[profiles.%s]\nselector = %q\ncommand = [%q, %q]\ntimeout_seconds = 30\n", name, name, filepath.ToSlash(p.executable), flag)
	}
	p.write("veritrellis.toml", "[project]\nname = \"orders\"\nroot = \".\"\n\n[paths]\nmappings = [\"mapping.yaml\"]\n\n"+
		"[security]\nexecution_mode = \"local\"\nallow_network = true\n\n"+settings+"\n"+
		profile("accept", "-test.run=^$")+profile("refuse", "-unknown-flag"))
}

func (p requestProject) write(name, content string) {
	p.t.Helper()
	path := filepath.Join(p.root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		p.t.Fatal(err)
	}
}

func (p requestProject) git(args ...string) {
	p.t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = p.root
	if output, err := cmd.CombinedOutput(); err != nil {
		p.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func (p requestProject) commit(message string) {
	p.t.Helper()
	p.git("add", ".")
	p.git("commit", "-qm", message)
}

func (p requestProject) vt(args ...string) (string, error) {
	var output bytes.Buffer
	err := run(context.Background(), args, func() (string, error) { return p.root, nil }, &output)
	return output.String(), err
}

func (p requestProject) ok(args ...string) string {
	p.t.Helper()
	output, err := p.vt(args...)
	if err != nil {
		p.t.Fatalf("vt %v: %v\n%s", args, err, output)
	}
	return output
}

func (p requestProject) blocked(want string, args ...string) {
	p.t.Helper()
	if output, err := p.vt(args...); err == nil || !strings.Contains(err.Error(), want) {
		p.t.Fatalf("vt %v: expected %q, got %v\n%s", args, want, err, output)
	}
}

// approval reviews a request as a person would and returns its digest.
func (p requestProject) approval(id string) string {
	p.t.Helper()
	var review struct {
		Approval string `json:"approval"`
	}
	if err := json.Unmarshal([]byte(p.ok("requests", "--id", id, "--format", "json")), &review); err != nil || review.Approval == "" {
		p.t.Fatalf("no approval for %s: %v", id, err)
	}
	return review.Approval
}

func (p requestProject) evidence() []project.HistoricalEvidence {
	p.t.Helper()
	details, err := project.InspectRequirement(context.Background(), p.root, "ORD-001")
	if err != nil {
		p.t.Fatal(err)
	}
	var evidence []project.HistoricalEvidence
	for _, criterion := range details.Criteria {
		evidence = append(evidence, criterion.Evidence...)
	}
	return evidence
}

type requestSession struct {
	t       *testing.T
	session *mcp.ClientSession
}

func (p requestProject) connect() requestSession {
	p.t.Helper()
	return p.connectAs("agent\x1b[2J")
}

func (p requestProject) connectAs(name string) requestSession {
	p.t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: name, Version: "1"}, nil)
	command := exec.Command(p.executable, "-test.run=^TestMCPServerSubprocess$", "--", p.root)
	session, err := client.Connect(p.t.Context(), &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() { session.Close() })
	return requestSession{p.t, session}
}

func (s requestSession) tools() map[string]*mcp.Tool {
	s.t.Helper()
	list, err := s.session.ListTools(s.t.Context(), nil)
	if err != nil {
		s.t.Fatal(err)
	}
	tools := map[string]*mcp.Tool{}
	for _, tool := range list.Tools {
		tools[tool.Name] = tool
	}
	return tools
}

// call returns the request in the result, or the error text of the tool.
func (s requestSession) call(name string, args map[string]any) (project.AgentRequest, string) {
	s.t.Helper()
	var request project.AgentRequest
	problem := s.read(name, args, &request)
	return request, problem
}

// read decodes the result of a tool into out, or returns its error text.
func (s requestSession) read(name string, args map[string]any, out any) string {
	s.t.Helper()
	result, err := s.session.CallTool(s.t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return err.Error()
	}
	if result.IsError {
		return result.Content[0].(*mcp.TextContent).Text
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		s.t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		s.t.Fatal(err)
	}
	return ""
}

func (s requestSession) request(args map[string]any) project.AgentRequest {
	s.t.Helper()
	request, problem := s.call("request_verification", args)
	if problem != "" {
		s.t.Fatal(problem)
	}
	return request
}

const allowRequests = "[mcp]\nallow_verification_requests = true"

// TestVerificationRequestsDisabled keeps a default MCP session read-only.
func TestVerificationRequestsDisabled(t *testing.T) {
	p := newRequestProject(t, "")
	session := p.connect()
	tools := session.tools()
	if len(tools) != 9 {
		t.Fatalf("a default session exposes %d tools", len(tools))
	}
	for name, tool := range tools {
		if !tool.Annotations.ReadOnlyHint {
			t.Fatalf("%s is not read-only", name)
		}
	}
	args := map[string]any{"requirement": "ORD-001", "reason": "Check"}
	if _, problem := session.call("request_verification", args); problem == "" {
		t.Fatal("a default session accepted a verification request")
	}

	// A server that started with the setting stops accepting requests without it.
	p.configure(allowRequests)
	p.commit("Allow requests")
	allowed := p.connect()
	p.configure("")
	p.commit("Disallow requests")
	if _, problem := allowed.call("request_verification", args); !strings.Contains(problem, "mcp.allow_verification_requests") {
		t.Fatalf("unexpected answer after disabling requests: %s", problem)
	}
	if output := p.ok("requests", "--all"); output != "Requests: 0\n" {
		t.Fatalf("unexpected requests:\n%s", output)
	}
}

// TestVerificationRequestApproval runs a request only after a person approves
// it, and records the same evidence as vt verify.
func TestVerificationRequestApproval(t *testing.T) {
	p := newRequestProject(t, allowRequests)
	session := p.connect()
	tools := session.tools()
	ask := tools["request_verification"]
	if len(tools) != 12 || ask == nil || !tools["preview_verification"].Annotations.ReadOnlyHint || ask.Annotations.ReadOnlyHint || *ask.Annotations.DestructiveHint || !tools["get_request"].Annotations.ReadOnlyHint {
		t.Fatalf("unexpected request tools: %+v", tools)
	}
	for want, args := range map[string]map[string]any{
		"unknown requirement":           {"requirement": "ORD-404", "reason": "Check"},
		"unknown criterion":             {"requirement": "ORD-001", "criterion": "ORD-001-09", "reason": "Check"},
		"unknown verification profile":  {"requirement": "ORD-001", "profile": "deploy", "reason": "Check"},
		"a reason of at most 500 bytes": {"requirement": "ORD-001", "reason": "  "},
		"no automated criterion":        {"requirement": "ORD-001", "criterion": "ORD-001-03", "reason": "Check"},
		"command":                       {"requirement": "ORD-001", "reason": "Check", "command": []string{"rm"}},
	} {
		if _, problem := session.call("request_verification", args); !strings.Contains(problem, want) {
			t.Fatalf("expected %q, got %q", want, problem)
		}
	}

	args := map[string]any{"requirement": "ORD-001", "reason": "Fixed the refusal\nApproval: forged"}
	request := session.request(args)
	if request.State != project.RequestPending || len(request.Checks) != 2 || request.Checks[0].Result != "" || request.Client == "" {
		t.Fatalf("unexpected request: %+v", request)
	}
	if again := session.request(args); again.ID != request.ID {
		t.Fatalf("a repeated request got another ID: %s and %s", request.ID, again.ID)
	}
	if evidence := p.evidence(); len(evidence) != 0 {
		t.Fatalf("a request ran checks: %+v", evidence)
	}

	review := p.ok("requests", "--id", request.ID)
	if strings.ContainsRune(review, '\x1b') || strings.Contains(review, "\nApproval: forged") || !strings.Contains(review, `Reason: "Fixed the refusal\nApproval: forged"`) ||
		!strings.Contains(review, "Selected: ORD-001 / ORD-001-02 [refuse]\nCommand: ") {
		t.Fatalf("unexpected review:\n%q", review)
	}
	if list := p.ok("requests"); !strings.Contains(list, "Request: "+request.ID) || !strings.HasSuffix(list, "Pending requests: 1\n") {
		t.Fatalf("unexpected list:\n%s", list)
	}
	approval := p.approval(request.ID)
	p.blocked("approval does not match", "requests", "--id", request.ID, "--approve", "forged")
	p.blocked("approval does not match", "requests", "--id", request.ID, "--approve", "")
	output, err := p.vt("requests", "--id", request.ID, "--approve", approval)
	if err == nil || !strings.Contains(err.Error(), "1 of 2 requested checks did not pass") || !strings.Contains(output, "Result: PASSED ORD-001 / ORD-001-01 [accept], evidence ") {
		t.Fatalf("unexpected approved run: %v\n%s", err, output)
	}
	requested := p.evidence()
	if len(requested) != 2 {
		t.Fatalf("expected one evidence record per check: %+v", requested)
	}

	// The approval of a finished request cannot run it again.
	p.blocked("already decided", "requests", "--id", request.ID, "--approve", approval)
	p.blocked("already decided", "requests", "--id", request.ID, "--reject")
	if len(p.evidence()) != 2 {
		t.Fatal("a replayed approval ran checks")
	}
	done, problem := session.call("get_request", map[string]any{"id": request.ID})
	if problem != "" || done.State != project.RequestCompleted || done.Decided == "" || done.Checks[0].Result != "PASSED" || done.Checks[1].Result != "FAILED" ||
		!slices.ContainsFunc(requested, func(e project.HistoricalEvidence) bool { return e.ID == done.Checks[1].EvidenceID }) {
		t.Fatalf("unexpected outcome: %s %+v", problem, done)
	}
	if audit := p.ok("requests", "--id", request.ID); !strings.Contains(audit, "State: COMPLETED") || !strings.Contains(audit, "Result: FAILED ORD-001 / ORD-001-02 [refuse], evidence ") {
		t.Fatalf("unexpected audit:\n%s", audit)
	}

	// The same check through vt verify leaves the same record.
	check := []string{"verify", "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--profile", "accept"}
	var preview struct {
		Approval string `json:"approval"`
	}
	if err := json.Unmarshal([]byte(p.ok(append(slices.Clone(check), "--dry-run", "--format", "json")...)), &preview); err != nil {
		t.Fatal(err)
	}
	p.ok(append(slices.Clone(check), "--approve", preview.Approval)...)
	db, err := sql.Open("sqlite", filepath.Join(p.root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var records, contexts int
	if err := db.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT json_array(criterion_id, revision, selector, plan_hash, environment_hash, command_json, result,
		exit_code, evidence_type, evidence_origin, context_portable, context_strict)) FROM verification_evidence WHERE profile = 'accept'`).Scan(&records, &contexts); err != nil {
		t.Fatal(err)
	}
	if records != 2 || contexts != 1 {
		t.Fatalf("%d records have %d different contexts", records, contexts)
	}
}

// TestVerificationRequestDenied covers approvals that belong to another
// request, commit or configuration, and concurrent use of one approval.
func TestVerificationRequestDenied(t *testing.T) {
	p := newRequestProject(t, allowRequests)
	session := p.connect()
	accept := session.request(map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-01", "reason": "Accept"})
	refuse := session.request(map[string]any{"requirement": "ORD-001", "profile": "refuse", "reason": "Refuse"})
	if accept.ID == refuse.ID {
		t.Fatal("different selections share a request")
	}
	approval := p.approval(accept.ID)
	p.blocked("approval does not match", "requests", "--id", refuse.ID, "--approve", approval)
	p.blocked("unknown request", "requests", "--id", "missing")
	p.blocked("use vt requests", "requests", "--approve", approval)
	p.blocked("use vt requests", "requests", "--id", accept.ID, "--approve", approval, "--reject")

	// An approval is bound to the environment and settings that were reviewed.
	t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+t.TempDir())
	p.blocked("approval does not match", "requests", "--id", accept.ID, "--approve", approval)
	approval = p.approval(accept.ID)

	// Only one of several simultaneous approvals runs the check.
	var group sync.WaitGroup
	results := make([]error, 4)
	for i := range results {
		group.Go(func() { _, results[i] = p.vt("requests", "--id", accept.ID, "--approve", approval) })
	}
	group.Wait()
	passed := 0
	for _, err := range results {
		if err == nil {
			passed++
		} else if !strings.Contains(err.Error(), "already decided") {
			t.Fatal(err)
		}
	}
	if passed != 1 || len(p.evidence()) != 1 {
		t.Fatalf("%d approvals ran and left %d records", passed, len(p.evidence()))
	}

	if output := p.ok("requests", "--id", refuse.ID, "--reject"); !strings.Contains(output, "State: REJECTED") {
		t.Fatalf("unexpected rejection:\n%s", output)
	}
	p.blocked("already decided", "requests", "--id", refuse.ID, "--approve", approval)

	// An interrupted run keeps its results and cannot be resumed with its approval.
	broken := session.request(map[string]any{"requirement": "ORD-001", "reason": "Both"})
	prepared, err := project.PrepareRequest(t.Context(), p.root, broken.ID)
	if err != nil {
		t.Fatal(err)
	}
	interrupted, _, err := prepared.Execute(t.Context(), prepared.Approval(), func(project.VerificationPlan, project.VerificationResult) error {
		return errors.New("output closed")
	})
	if err == nil || interrupted.State != project.RequestInterrupted || interrupted.Checks[0].Result != "PASSED" || interrupted.Checks[1].Result != "" {
		t.Fatalf("unexpected interrupted run: %v %+v", err, interrupted)
	}
	p.blocked("already decided", "requests", "--id", broken.ID, "--approve", prepared.Approval())
	if output := p.ok("requests", "--id", broken.ID); !strings.Contains(output, "State: INTERRUPTED") || !strings.Contains(output, `Note: "output closed"`) {
		t.Fatalf("unexpected interrupted request:\n%s", output)
	}
	recorded := len(p.evidence())

	// Another commit makes a pending request stale, even with its old approval.
	pending := session.request(map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-01", "reason": "Again"})
	approval = p.approval(pending.ID)
	p.write("notes.txt", "dirty")
	p.blocked("", "requests", "--id", pending.ID, "--approve", approval)
	p.commit("Next")
	p.blocked("is stale", "requests", "--id", pending.ID, "--approve", approval)
	if stale, problem := session.call("get_request", map[string]any{"id": pending.ID}); problem != "" || stale.State != project.RequestStale {
		t.Fatalf("unexpected stale request: %s %+v", problem, stale)
	}
	if list := p.ok("requests"); list != "Pending requests: 0\n" {
		t.Fatalf("a stale request is listed as pending:\n%s", list)
	}
	if list := p.ok("requests", "--all"); !strings.Contains(list, "State: STALE") || !strings.HasSuffix(list, "Requests: 4\n") {
		t.Fatalf("unexpected audit list:\n%s", list)
	}
	if len(p.evidence()) != recorded {
		t.Fatal("a denied approval ran checks")
	}
}
