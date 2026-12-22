package localmcp

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

type emptyInput struct{}

type requirementInput struct {
	ID string `json:"id" jsonschema:"Imported requirement ID from list_requirements"`
}

type statusInput struct {
	Summary bool `json:"summary,omitempty" jsonschema:"Return counts and requirement states without criteria, files or tasks"`
}

type listInput struct {
	State   string `json:"state,omitempty" jsonschema:"Filter by VERIFIED, FAILED, PARTIALLY_VERIFIED or NEEDS_REVIEW"`
	Limit   int    `json:"limit,omitempty" jsonschema:"Requirements per page, from 1 to 200. Defaults to 50"`
	Cursor  string `json:"cursor,omitempty" jsonschema:"next_cursor from the previous page, with the same state filter"`
	Summary bool   `json:"summary,omitempty" jsonschema:"Return requirement states without criteria, files or tasks"`
}

type impactInput struct {
	Paths []string `json:"paths" jsonschema:"Between 1 and 500 explicit project-relative file paths"`
}

type latestInput struct {
	ID    string `json:"id" jsonschema:"Imported requirement ID"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum records, from 1 to 100. Defaults to 10"`
}

type trendInput struct {
	// Limit is a pointer so an explicit 0 is rejected instead of selecting the default.
	Limit   *int `json:"limit,omitempty" jsonschema:"Number of first-parent revisions, from 1 to 100. Defaults to 10"`
	Summary bool `json:"summary,omitempty" jsonschema:"Return counts, gaps, scope changes, regressions and recoveries without each requirement's state and evidence IDs"`
}

// maxTrendRevisions bounds MCP trend responses below the CLI maximum, because
// each revision lists every requirement in scope.
const maxTrendRevisions = 100

type queryContext struct {
	Revision      string `json:"revision,omitempty"`
	ContextIssue  string `json:"context_issue,omitempty"`
	EvidenceIssue string `json:"evidence_issue,omitempty"`
}

type failedCheck struct {
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion"`
	Selector    string `json:"selector,omitempty"`
	Profile     string `json:"profile,omitempty"`
	EvidenceID  int64  `json:"evidence_id"`
	FailureKind string `json:"failure_kind,omitempty"`
}

type failureList struct {
	queryContext
	Failures []failedCheck `json:"failures"`
}

type coverage struct {
	queryContext
	Mapped   []string `json:"mapped_criteria"`
	Unmapped []string `json:"unmapped_criteria"`
	Pending  []string `json:"pending_criteria"`
	Manual   []string `json:"manual_criteria"`
}

type evidenceEntry struct {
	Criterion string                      `json:"criterion"`
	Automated *project.HistoricalEvidence `json:"automated,omitempty"`
	Manual    *project.ManualEvidence     `json:"manual,omitempty"`
}

type evidenceList struct {
	Evidence []evidenceEntry `json:"evidence"`
}

// Serve exposes read-only queries for one project over the MCP stdio transport,
// plus the request tools that the project configuration allows.
// An empty root selects the working directory. The server starts and lists its
// tools even when the project is missing, so clients and indexers can inspect
// it; each query then reports why the project is unavailable.
func Serve(ctx context.Context, root, version string) error {
	resolved, err := resolveProject(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vt mcp serve:", err)
	}
	return newServer(resolved, err, version).Run(ctx, &mcp.StdioTransport{})
}

func resolveProject(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("no VeriTrellis project available: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return root, fmt.Errorf("no VeriTrellis project available at %s: %w", root, err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return resolved, fmt.Errorf("no VeriTrellis project available at %s: %w", resolved, err)
	}
	if !info.IsDir() {
		return resolved, fmt.Errorf("no VeriTrellis project available: %s is not a directory", resolved)
	}
	return resolved, nil
}

func newServer(root string, unavailable error, version string) *mcp.Server {
	if version == "" {
		version = "dev"
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "veritrellis", Title: "VeriTrellis", Version: version}, nil)
	if unavailable != nil {
		unavailable = fmt.Errorf("%w; start the server with --project <path> pointing to a project initialized with vt init", unavailable)
	}
	status := func(ctx context.Context) (project.Status, error) { return project.ReadOnlyStatus(ctx, root) }
	pages := newStatusPages(status, func(ctx context.Context) (string, error) { return project.ReadOnlyStatusToken(ctx, root) })
	inspect := func(ctx context.Context, id string) (project.RequirementDetails, error) {
		if strings.TrimSpace(id) == "" || len(id) > 256 {
			return project.RequirementDetails{}, errors.New("id must be a nonempty requirement ID of at most 256 bytes")
		}
		return project.InspectRequirement(ctx, root, id)
	}
	addQuery(server, unavailable, "get_project_status", "Project verification status", "Read the current verification state of the configured project. Use summary for counts and requirement states without criteria; large projects return large full results.", func(ctx context.Context, in statusInput) (statusResult, error) {
		data, err := status(ctx)
		return statusView(data, in.Summary), err
	})
	addQuery(server, unavailable, "list_requirements", "List requirements", "List requirements and criteria in pages of up to 200, optionally filtered by requirement state. Pass next_cursor to read the next page; summary leaves out criteria.", func(ctx context.Context, in listInput) (requirementList, error) {
		switch in.State {
		case "", "VERIFIED", "FAILED", "PARTIALLY_VERIFIED", "NEEDS_REVIEW":
		default:
			return requirementList{}, fmt.Errorf("unknown requirement state %q", in.State)
		}
		return pages.list(ctx, in)
	})
	addQuery(server, unavailable, "get_requirement_details", "Requirement details", "Read an imported requirement, its criteria, links and historical evidence.", func(ctx context.Context, in requirementInput) (project.RequirementDetails, error) {
		return inspect(ctx, in.ID)
	})
	addQuery(server, unavailable, "list_failed_verifications", "Failed verifications", "List current failed automated checks and manual reviews.", func(ctx context.Context, _ emptyInput) (failureList, error) {
		data, err := status(ctx)
		return failedChecks(data), err
	})
	addQuery(server, unavailable, "get_requirement_coverage", "Requirement coverage", "Show mapped, unmapped, manual and pending criteria for a requirement.", func(ctx context.Context, in requirementInput) (coverage, error) {
		data, err := status(ctx)
		if err != nil {
			return coverage{}, err
		}
		for _, item := range data.Requirements {
			if item.ID == in.ID {
				return summarizeCoverage(data, item), nil
			}
		}
		return coverage{}, fmt.Errorf("unknown requirement %q", in.ID)
	})
	addQuery(server, unavailable, "get_affected_requirements", "Requirements affected by changed paths", "Find requirements explicitly linked to changed project-relative paths and, with impact.graph, criteria inferred through reverse dependencies with their path.", func(ctx context.Context, in impactInput) (project.PathImpact, error) {
		return project.AffectedRequirements(ctx, root, in.Paths)
	})
	addQuery(server, unavailable, "get_latest_evidence", "Latest evidence", "Return the most recent stored automated and manual evidence for a requirement, including historical records.", func(ctx context.Context, in latestInput) (evidenceList, error) {
		if in.Limit < 0 || in.Limit > 100 {
			return evidenceList{}, errors.New("limit must be between 1 and 100")
		}
		if in.Limit == 0 {
			in.Limit = 10
		}
		item, err := inspect(ctx, in.ID)
		if err != nil {
			return evidenceList{}, err
		}
		return latestEvidence(item, in.Limit), nil
	})
	addQuery(server, unavailable, "get_verification_trend", "Verification trend", "Summarize recorded verification along recent first-parent revisions of HEAD, oldest first: counts, gaps, regressions, recoveries, scope changes and evidence IDs. Each revision lists every requirement in scope; use summary to leave those lists out.", func(ctx context.Context, in trendInput) (trendResult, error) {
		limit := project.DefaultTrendLimit
		if in.Limit != nil {
			limit = *in.Limit
		}
		if limit < 1 || limit > maxTrendRevisions {
			return trendResult{}, fmt.Errorf("limit must be between 1 and %d", maxTrendRevisions)
		}
		trend, err := project.ReadVerificationTrend(ctx, root, limit)
		if err != nil {
			return trendResult{}, err
		}
		return trendView(trend, in.Summary), nil
	})
	addQuery(server, unavailable, "get_flaky_checks", "Flaky checks", "Flag checks that both passed and failed on the same revision and execution context, once quality.minimum_attempts passing or failing attempts exist, with the evidence IDs behind each flag. Mixed checks with fewer attempts are UNCONFIRMED; timeouts and execution errors are listed separately and never count as failures. Consistent checks without execution errors are only counted. Listed checks come in pages of up to 500 (100 by default) with all their evidence IDs; pass next_cursor for the next page.", func(ctx context.Context, in flakyInput) (flakyResult, error) {
		quality, err := project.ReadTestQuality(ctx, root, false)
		if err != nil {
			return flakyResult{}, err
		}
		return pageFlaky(quality, in.Limit, in.Cursor)
	})
	if unavailable == nil && project.AllowsVerificationRequests(root) {
		addRequestTools(server, root)
	}
	return server
}

// addQuery registers a read-only, idempotent query that touches only the local project.
func addQuery[In, Out any](server *mcp.Server, unavailable error, name, title, description string, query func(context.Context, In) (Out, error)) {
	tool := &mcp.Tool{Name: name, Title: title, Description: description, Annotations: &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(false),
	}}
	mcp.AddTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		if unavailable != nil {
			var zero Out
			return nil, zero, unavailable
		}
		out, err := query(ctx, in)
		return nil, out, err
	})
}

func queryInfo(data project.Status) queryContext {
	return queryContext{Revision: data.Revision, ContextIssue: data.ContextIssue, EvidenceIssue: data.EvidenceIssue}
}

func failedChecks(data project.Status) failureList {
	result := failureList{queryInfo(data), []failedCheck{}}
	for _, item := range data.Requirements {
		for _, criterion := range item.Criteria {
			if review := criterion.ManualReview; review != nil && review.Result == "FAILED" {
				result.Failures = append(result.Failures, failedCheck{Requirement: item.ID, Criterion: criterion.ID, EvidenceID: review.ID})
			}
			for _, check := range criterion.Checks {
				for _, evidence := range check.Evidence {
					if evidence.Result == "FAILED" {
						result.Failures = append(result.Failures, failedCheck{item.ID, criterion.ID, check.Selector, evidence.Profile, evidence.ID, evidence.FailureKind})
					}
				}
			}
		}
	}
	return result
}

func summarizeCoverage(data project.Status, item project.RequirementStatus) coverage {
	result := coverage{queryInfo(data), []string{}, []string{}, []string{}, []string{}}
	for _, criterion := range item.Criteria {
		switch {
		case criterion.Manual:
			result.Manual = append(result.Manual, criterion.ID)
		case len(criterion.Checks) > 0:
			result.Mapped = append(result.Mapped, criterion.ID)
		default:
			result.Unmapped = append(result.Unmapped, criterion.ID)
		}
		if criterion.State == "PENDING" {
			result.Pending = append(result.Pending, criterion.ID)
		}
	}
	return result
}

func (entry evidenceEntry) timeAndID() (string, int64) {
	if entry.Automated != nil {
		return entry.Automated.Recorded, entry.Automated.ID
	}
	return entry.Manual.Recorded, entry.Manual.ID
}

func latestEvidence(item project.RequirementDetails, limit int) evidenceList {
	result := evidenceList{Evidence: []evidenceEntry{}}
	for _, criterion := range item.Criteria {
		for i := range criterion.Evidence {
			result.Evidence = append(result.Evidence, evidenceEntry{Criterion: criterion.ID, Automated: &criterion.Evidence[i]})
		}
		for i := range criterion.ManualEvidence {
			result.Evidence = append(result.Evidence, evidenceEntry{Criterion: criterion.ID, Manual: &criterion.ManualEvidence[i]})
		}
	}
	slices.SortStableFunc(result.Evidence, func(a, b evidenceEntry) int {
		aTime, aID := a.timeAndID()
		bTime, bID := b.timeAndID()
		return cmp.Or(cmp.Compare(bTime, aTime), cmp.Compare(bID, aID))
	})
	result.Evidence = result.Evidence[:min(limit, len(result.Evidence))]
	return result
}
