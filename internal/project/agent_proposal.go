package project

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	maxProposedTests     = 20
	maxReviewDescription = 4000
)

// ProposedMapping links tests to the criterion of a request.
type ProposedMapping struct {
	Tests []string `json:"tests"`
	// File is the mapping file that the approved proposal changed.
	File string `json:"file,omitempty"`
}

// ProposedReview is a manual review drafted by an agent. It becomes evidence
// only when a person confirms it with their name.
type ProposedReview struct {
	Result      string `json:"result"`
	Description string `json:"description"`
	Author      string `json:"author,omitempty"`
	EvidenceID  int64  `json:"evidence_id,omitempty"`
}

// MappingProposal asks to link existing tests to a criterion.
type MappingProposal struct {
	Requirement, Criterion, Reason, Client string
	Tests                                  []string
}

// ProposeMapping records a proposal to link tests to a criterion. It changes
// no mapping file.
func ProposeMapping(ctx context.Context, root string, in MappingProposal) (AgentRequest, error) {
	if err := checkRequest(in.Requirement, &in.Reason); err != nil {
		return AgentRequest{}, err
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return AgentRequest{}, err
	}
	if !cfg.MCP.AllowMappingProposals {
		return AgentRequest{}, errors.New("BLOCKED: the project does not set mcp.allow_mapping_proposals = true")
	}
	revision, err := headRevision(ctx, root)
	if err != nil {
		return AgentRequest{}, err
	}
	request := AgentRequest{Kind: RequestKindMapping, State: RequestPending, Revision: revision, Requirement: in.Requirement, Criterion: in.Criterion,
		Reason: in.Reason, Client: clip(in.Client), RequestPayload: RequestPayload{Mapping: &ProposedMapping{Tests: in.Tests}}}
	if _, err := planProposedMapping(ctx, root, cfg, request); err != nil {
		return AgentRequest{}, err
	}
	return request, recordRequest(ctx, root, cfg, &request)
}

// planProposedMapping validates a proposal against the current worktree.
func planProposedMapping(ctx context.Context, root string, cfg configuration, request AgentRequest) (mappingEdit, error) {
	tests := request.Mapping.Tests
	if len(tests) == 0 || len(tests) > maxProposedTests {
		return mappingEdit{}, fmt.Errorf("propose between 1 and %d tests", maxProposedTests)
	}
	criterion, details, err := inspectCriterion(ctx, root, request.Requirement, request.Criterion)
	if err != nil {
		return mappingEdit{}, err
	}
	if len(criterion.ManualSources) != 0 {
		return mappingEdit{}, fmt.Errorf("criterion %q is configured for manual review", criterion.ID)
	}
	inventory, err := testInventory(ctx, root, cfg)
	if err != nil {
		return mappingEdit{}, err
	}
	for i, test := range tests {
		if !slices.ContainsFunc(inventory, func(known localTest) bool { return known.Selector == test }) {
			return mappingEdit{}, fmt.Errorf("unknown test selector %q: no profile, Go test or pytest function declares it", test)
		}
		if slices.Contains(tests[:i], test) || slices.ContainsFunc(criterion.Tests, func(link TestLink) bool { return link.Selector == test }) {
			return mappingEdit{}, fmt.Errorf("test %q is already linked to criterion %q", test, criterion.ID)
		}
	}
	return planMappingEdit(root, cfg, details.MappingID(), criterion.MappingID(), tests)
}

func inspectCriterion(ctx context.Context, root, requirement, criterion string) (CriterionDetails, RequirementDetails, error) {
	details, err := InspectRequirement(ctx, root, requirement)
	if err != nil {
		return CriterionDetails{}, details, err
	}
	index := slices.IndexFunc(details.Criteria, func(item CriterionDetails) bool { return item.ID == criterion })
	if index < 0 {
		return CriterionDetails{}, details, fmt.Errorf("unknown criterion %q for requirement %q", criterion, requirement)
	}
	return details.Criteria[index], details, nil
}

func prepareMapping(ctx context.Context, root string, request AgentRequest) (RequestPlan, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RequestPlan{}, err
	}
	edit, err := planProposedMapping(ctx, root, cfg, request)
	return RequestPlan{Request: request, edit: edit, root: root, cfg: cfg}, err
}

// MappingDiff shows the exact change that approving a mapping proposal makes.
func (plan RequestPlan) MappingDiff() string { return plan.edit.diff() }

// UnprofiledTests lists the proposed tests that no configured profile runs.
func (plan RequestPlan) UnprofiledTests() []string {
	var missing []string
	for _, test := range plan.Request.Mapping.Tests {
		found := len(plan.cfg.scopedProfiles(test)) != 0
		for _, profile := range plan.cfg.Profiles {
			found = found || profile.Selector == test
		}
		if !found {
			missing = append(missing, test)
		}
	}
	return missing
}

// SelectionIssues explains the proposed tests that verification would block
// once linked, because several reusable groups match them or none can run them.
func (plan RequestPlan) SelectionIssues() []string {
	explicit := plan.cfg.profilesBySelector()
	var issues []string
	for _, test := range plan.Request.Mapping.Tests {
		if plan.cfg.selectionIssues[test] == "" && len(explicit[test]) != 0 {
			continue
		}
		candidates, _, rejected := plan.cfg.matchScopes(test)
		if issue := plan.cfg.selectionIssue(test, candidates, rejected); issue != "" {
			issues = append(issues, issue)
		}
	}
	return issues
}

// ApplyMapping writes an approved proposal to its mapping file. The person
// commits the change, and only a later verification supplies evidence.
func (plan RequestPlan) ApplyMapping(ctx context.Context, approval string) (AgentRequest, error) {
	if (plan.Request.Kind != RequestKindMapping && plan.Request.Kind != RequestKindSuggestion) || plan.Request.Mapping == nil {
		return plan.Request, errors.New("BLOCKED: expected a mapping proposal")
	}
	return plan.complete(ctx, approval, func(request *AgentRequest) error {
		if err := plan.edit.apply(plan.root); err != nil {
			return err
		}
		mapping := *request.Mapping
		mapping.File = plan.edit.path
		request.Mapping = &mapping
		return nil
	})
}

// ReviewProposal asks a person to confirm a manual review.
type ReviewProposal struct {
	Requirement, Criterion, Result, Description, Reason, Client string
}

// ProposeReview records a manual review drafted by an agent. It records no
// evidence.
func ProposeReview(ctx context.Context, root string, in ReviewProposal) (AgentRequest, error) {
	if err := checkRequest(in.Requirement, &in.Reason); err != nil {
		return AgentRequest{}, err
	}
	review := ProposedReview{Result: strings.ToUpper(strings.TrimSpace(in.Result)), Description: strings.TrimSpace(in.Description)}
	if review.Result != "PASSED" && review.Result != "FAILED" {
		return AgentRequest{}, errors.New("manual result must be passed or failed")
	}
	if review.Description == "" || len(review.Description) > maxReviewDescription {
		return AgentRequest{}, fmt.Errorf("a description of at most %d bytes is required", maxReviewDescription)
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return AgentRequest{}, err
	}
	if !cfg.MCP.AllowManualEvidenceProposals {
		return AgentRequest{}, errors.New("BLOCKED: the project does not set mcp.allow_manual_evidence_proposals = true")
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return AgentRequest{}, err
	}
	request := AgentRequest{Kind: RequestKindManual, State: RequestPending, Revision: revision, Requirement: in.Requirement, Criterion: in.Criterion,
		Reason: in.Reason, Client: clip(in.Client), RequestPayload: RequestPayload{Review: &review}}
	if _, err := prepareReview(ctx, root, request); err != nil {
		return AgentRequest{}, err
	}
	return request, recordRequest(ctx, root, cfg, &request)
}

func prepareReview(ctx context.Context, root string, request AgentRequest) (RequestPlan, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RequestPlan{}, err
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return RequestPlan{}, err
	}
	if revision != request.Revision {
		return RequestPlan{}, fmt.Errorf("BLOCKED: request %s is stale: it was made for commit %s", request.ID, request.Revision)
	}
	criterion, details, err := inspectCriterion(ctx, root, request.Requirement, request.Criterion)
	if err != nil {
		return RequestPlan{}, err
	}
	if len(criterion.ManualSources) == 0 {
		return RequestPlan{}, fmt.Errorf("criterion %q is not configured for manual review", criterion.ID)
	}
	review := fingerprint([]string{manualFingerprint(details, criterion), request.Review.Result, request.Review.Description})
	return RequestPlan{Request: request, review: review, root: root, cfg: cfg}, nil
}

// ConfirmReview records an approved review as manual evidence under the name
// of the person who confirms it.
func (plan RequestPlan) ConfirmReview(ctx context.Context, approval, author string) (AgentRequest, error) {
	if plan.Request.Kind != RequestKindManual || plan.Request.Review == nil {
		return plan.Request, errors.New("BLOCKED: expected a manual proposal")
	}
	author = strings.TrimSpace(author)
	if author == "" {
		return plan.Request, errors.New("confirm a manual review with --author and the name of the reviewer")
	}
	return plan.complete(ctx, approval, func(request *AgentRequest) error {
		review := *request.Review
		evidence, err := AddManualEvidence(ctx, plan.root, ManualReview{Requirement: request.Requirement, Criterion: request.Criterion,
			Author: author, Description: review.Description, Result: review.Result})
		if err != nil {
			return err
		}
		review.Author, review.EvidenceID = author, evidence.ID
		request.Review = &review
		return nil
	})
}
