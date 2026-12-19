package localmcp

import "veritrellis/internal/project"

// trendResult is the verification trend as returned by get_verification_trend.
// Full mode matches vt history --trend --format json; summary mode leaves out
// the per-requirement states and evidence IDs of every revision.
type trendResult struct {
	Head      string          `json:"head"`
	Path      string          `json:"path"`
	Limit     int             `json:"limit"`
	Summary   bool            `json:"summary,omitempty"`
	Revisions []trendRevision `json:"revisions"`
}

type trendRevision struct {
	project.TrendRevision
	// Requirements shadows the embedded field, so summary mode can leave it out
	// while full mode keeps the key even for a revision without requirements.
	Requirements *[]project.TrendRequirement `json:"requirements,omitempty"`
}

func trendView(trend project.VerificationTrend, summary bool) trendResult {
	result := trendResult{trend.Head, trend.Path, trend.Limit, summary, make([]trendRevision, 0, len(trend.Revisions))}
	for _, revision := range trend.Revisions {
		entry := trendRevision{TrendRevision: revision}
		if !summary {
			entry.Requirements = &revision.Requirements
		}
		entry.TrendRevision.Requirements = nil
		result.Revisions = append(result.Revisions, entry)
	}
	return result
}
