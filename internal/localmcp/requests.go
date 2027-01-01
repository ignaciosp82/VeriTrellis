package localmcp

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

type verificationRequestInput struct {
	Requirement string `json:"requirement" jsonschema:"Imported requirement ID to verify"`
	Criterion   string `json:"criterion,omitempty" jsonschema:"Only this criterion. Defaults to every automated criterion of the requirement"`
	Profile     string `json:"profile,omitempty" jsonschema:"Only this configured verification profile, or a reusable group with match_prefix. Defaults to every profile of the mapped tests"`
	Isolated    bool   `json:"isolated,omitempty" jsonschema:"Run distinct cases in separate launches instead of one per group"`
	Reason      string `json:"reason" jsonschema:"Why the checks should run, for the person who decides. At most 500 bytes"`
}

type verificationPreviewInput struct {
	Requirement string `json:"requirement" jsonschema:"Imported requirement ID to preview"`
	Criterion   string `json:"criterion,omitempty" jsonschema:"Only this criterion. Defaults to every criterion of the requirement"`
	Profile     string `json:"profile,omitempty" jsonschema:"Only this configured verification profile, or a reusable group with match_prefix. Defaults to every profile of the mapped tests"`
	Isolated    bool   `json:"isolated,omitempty" jsonschema:"Preview distinct cases in separate launches"`
}

type mappingProposalInput struct {
	Requirement string   `json:"requirement" jsonschema:"Imported requirement ID"`
	Criterion   string   `json:"criterion" jsonschema:"Criterion ID that the tests verify"`
	Tests       []string `json:"tests" jsonschema:"Exact selectors of 1 to 20 existing tests, such as example.com/app/auth::TestExpired, tests/test_auth.py::test_expired or the selector of a configured profile"`
	Reason      string   `json:"reason" jsonschema:"How each test verifies the behavior of the criterion, for the person who decides. At most 500 bytes"`
}

type reviewProposalInput struct {
	Requirement string `json:"requirement" jsonschema:"Imported requirement ID"`
	Criterion   string `json:"criterion" jsonschema:"Criterion ID configured for manual review"`
	Result      string `json:"result" jsonschema:"Proposed result: passed or failed"`
	Description string `json:"description" jsonschema:"Observations that support the result, for the person to check. At most 4000 bytes"`
	Reason      string `json:"reason" jsonschema:"Why the review is needed now. At most 500 bytes"`
}

type requestInput struct {
	ID string `json:"id" jsonschema:"Request ID"`
}

// addRequestTools registers the request tools that the project allows. They
// only record and read requests: a person approves them with vt requests.
func addRequestTools(server *mcp.Server, root string, allowed project.RequestPermissions) {
	if allowed == (project.RequestPermissions{}) {
		return
	}
	if allowed.Verification {
		addVerificationRequest(server, root)
	}
	if allowed.MappingProposals {
		addMappingProposal(server, root)
	}
	if allowed.ManualEvidenceProposals {
		addReviewProposal(server, root)
	}
	addRequest(server, "get_request", "Read a request", "Read the state of a request or proposal whose permission is still enabled for this session. PENDING waits for a person, STARTED is being carried out, COMPLETED was carried out, INTERRUPTED stopped early, REJECTED was declined and STALE belongs to another commit. A completed verification has a result and evidence ID for each check: it ran, which does not mean that it passed.", true,
		func(ctx context.Context, _ string, in requestInput) (project.AgentRequest, error) {
			if strings.TrimSpace(in.ID) == "" || len(in.ID) > 64 {
				return project.AgentRequest{}, errors.New("id must be a request ID returned by a request tool")
			}
			return project.ReadMCPRequest(ctx, root, in.ID, allowed)
		})
}

func addVerificationRequest(server *mcp.Server, root string) {
	addRequest(server, "preview_verification", "Preview a verification request", "Show what request_verification would ask for with the same selection: the resolved selector, profile and command of each check, group for the cases that share a launch, excluded criteria, and blocked checks with the reusable groups that match an ambiguous selector. It records and runs nothing and gives no approval.", true,
		func(ctx context.Context, _ string, in verificationPreviewInput) (project.VerificationPreview, error) {
			return project.PreviewVerification(ctx, root, project.VerificationRequest{
				Requirement: in.Requirement, Criterion: in.Criterion, Profile: in.Profile, Isolated: in.Isolated})
		})
	addRequest(server, "request_verification", "Request a verification run", "Ask a person to run the mapped checks of a requirement at the current commit. This runs nothing: it records a request that a person reviews and approves with vt requests --id <id>. Commit your changes first. Repeating a pending request returns the same one. An ambiguous selector is refused: narrow the request to a criterion and choose a profile. Read the outcome with get_request.", false,
		func(ctx context.Context, client string, in verificationRequestInput) (project.AgentRequest, error) {
			return project.RequestVerification(ctx, root, project.VerificationRequest{
				Requirement: in.Requirement, Criterion: in.Criterion, Profile: in.Profile, Reason: in.Reason, Client: client, Isolated: in.Isolated})
		})
}

func addMappingProposal(server *mcp.Server, root string) {
	addRequest(server, "propose_mapping", "Propose a test link", "Propose linking existing tests to an acceptance criterion. This changes no file: it records a proposal whose exact diff a person reviews and applies with vt requests --id <id>. The tests must exist in the worktree or in a configured profile. An applied link is not evidence until the test runs through an approved verification.", false,
		func(ctx context.Context, client string, in mappingProposalInput) (project.AgentRequest, error) {
			return project.ProposeMapping(ctx, root, project.MappingProposal{
				Requirement: in.Requirement, Criterion: in.Criterion, Tests: in.Tests, Reason: in.Reason, Client: client})
		})
}

func addReviewProposal(server *mcp.Server, root string) {
	addRequest(server, "propose_manual_evidence", "Propose a manual review", "Draft the manual review of a criterion at the current commit. This records no evidence: a person checks the observations and confirms the review under their own name with vt requests --id <id>. Describe only what was observed. Commit your changes first.", false,
		func(ctx context.Context, client string, in reviewProposalInput) (project.AgentRequest, error) {
			return project.ProposeReview(ctx, root, project.ReviewProposal{Requirement: in.Requirement, Criterion: in.Criterion,
				Result: in.Result, Description: in.Description, Reason: in.Reason, Client: client})
		})
}

// addRequest registers a tool that records or reads requests for a person's
// decision. None of them is destructive or reaches outside the project.
func addRequest[In, Out any](server *mcp.Server, name, title, description string, readOnly bool, handle func(context.Context, string, In) (Out, error)) {
	tool := &mcp.Tool{Name: name, Title: title, Description: description, Annotations: &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    readOnly,
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(false),
	}}
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		client := ""
		if params := req.Session.InitializeParams(); params != nil && params.ClientInfo != nil {
			client = params.ClientInfo.Name
		}
		out, err := handle(ctx, client, in)
		return nil, out, err
	})
}
