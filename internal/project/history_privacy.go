package project

import (
	"errors"
	"regexp"
	"strings"
)

// These are disclosure projections, never input to official eligibility.
// Do not embed private records or add free-form strings to the wire types.
type sharedOutcome struct {
	ID     string `json:"id"`
	Result string `json:"result"`
	Manual bool   `json:"manual"`
}

type publicHistoryCounts struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	Timeout int `json:"timeout"`
	Errors  int `json:"errors"`
}

type historySummaryApproval struct {
	project, revision string
	counts            publicHistoryCounts
}

var errHistoryDisclosure = errors.New("history disclosure denied")

// The caller obtains project and revision from the verified private snapshot.
func (records bundleRecords) sharedOutcomes(project, revision string) ([]sharedOutcome, error) {
	if !sharedProject(project) || !commitID.MatchString(revision) || validateRecords(records, revision) != nil {
		return nil, errHistoryDisclosure
	}
	out := make([]sharedOutcome, 0, len(records.Automated)+len(records.Manual))
	for _, r := range records.Automated {
		out = append(out, sharedOutcome{objectID(project, "automated", 1, []byte(r.UID)), r.Result, false})
	}
	for _, r := range records.Manual {
		out = append(out, sharedOutcome{objectID(project, "manual", 1, []byte(r.UID)), r.Result, true})
	}
	return out, nil
}

// Approval comes from an independent review of the exact public payload.
func (records bundleRecords) publicSummary(project, revision string, approval *historySummaryApproval) (publicHistoryCounts, error) {
	var counts publicHistoryCounts
	if approval == nil || approval.project != project || approval.revision != revision {
		return counts, errHistoryDisclosure
	}
	rows, err := records.sharedOutcomes(project, revision)
	if err != nil {
		return counts, err
	}
	for _, r := range rows {
		switch r.Result {
		case "PASSED":
			counts.Passed++
		case "FAILED":
			counts.Failed++
		case "SKIPPED":
			counts.Skipped++
		case "TIMEOUT":
			counts.Timeout++
		case "ERROR":
			counts.Errors++
		default:
			return publicHistoryCounts{}, errHistoryDisclosure
		}
	}
	if counts != approval.counts {
		return publicHistoryCounts{}, errHistoryDisclosure
	}
	return counts, nil
}

type sharedArtifact struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Size   int    `json:"size"`
}

// Only reviewed logical names may cross the boundary. Never open these
// names as filesystem paths or include raw artifact bytes in a projection.
type historyArtifactPolicy struct {
	project  string
	approved map[sharedArtifact]bool
}

var artifactSegment = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)

func (p historyArtifactPolicy) reference(project, name string, data []byte) (sharedArtifact, error) {
	if p.project != project || !sharedProject(project) || len(p.approved) == 0 || len(name) > historyMaxKey {
		return sharedArtifact{}, errHistoryDisclosure
	}
	name = strings.ReplaceAll(name, `\`, "/")
	for _, part := range strings.Split(name, "/") {
		if !artifactSegment.MatchString(part) || strings.HasSuffix(part, ".") {
			return sharedArtifact{}, errHistoryDisclosure
		}
	}
	ref := sharedArtifact{name, objectID(project, "artifact", 1, data), len(data)}
	if !p.approved[ref] {
		return sharedArtifact{}, errHistoryDisclosure
	}
	return ref, nil
}
