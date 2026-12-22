package project

import "fmt"

type EvidenceClassification struct {
	Type      string `json:"evidence_type"`
	Origin    string `json:"origin"`
	Method    string `json:"method"`
	Freshness string `json:"freshness"`
}

func (p verificationProfile) validateEvidence() error {
	switch p.EvidenceType {
	case "", "test", "analysis", "documentation", "artifact", "infrastructure", "receipt":
	default:
		return fmt.Errorf("unsupported evidence_type %q", p.EvidenceType)
	}
	switch p.EvidenceOrigin {
	case "", "local", "docker", "github-actions", "gitlab-ci", "external":
	default:
		return fmt.Errorf("unsupported evidence_origin %q", p.EvidenceOrigin)
	}
	return nil
}

func (p VerificationPlan) evidenceSource() (string, string) {
	kind, origin := p.EvidenceType, p.EvidenceOrigin
	if kind == "" {
		kind = "unclassified"
		if p.ResultFormat == "go-test-json" || p.ResultFormat == "pytest" || p.ResultFormat == "junit-xml" {
			kind = "test"
		} else if isScanner(p.ResultFormat) || p.ResultFormat == mutationFormat {
			kind = "analysis"
		}
	}
	if origin == "" {
		origin = "local"
		if p.Docker != nil {
			origin = "docker"
		} else if kind == "receipt" {
			origin = "external"
		}
	}
	return kind, origin
}

func classifyEvidence(kind, origin string, active bool, revision, head string, summary *ReportSummary) EvidenceClassification {
	c := EvidenceClassification{Type: kind, Origin: origin, Method: "direct", Freshness: "historical"}
	switch kind {
	case "manual":
		c.Method = "review"
	case "receipt":
		c.Method = "recorded"
	case "unclassified":
		if origin == "unknown" {
			c.Method = "unknown"
		}
	}
	if active {
		summary.EvidenceTypes[kind]++
		c.Freshness = "current"
		if kind == "receipt" {
			c.Freshness = "reused"
		}
	} else if head != "" && revision == head {
		c.Freshness = "stale"
	}
	return c
}

func (s *ReportSummary) countSupport(row ReportCriterion) {
	if row.State != stateVerified {
		return
	}
	direct, external := false, false
	for _, e := range row.Evidence {
		if !e.Current || e.Result != "PASSED" {
			continue
		}
		direct = direct || e.Type == "test" && e.Method == "direct"
		external = external || e.Method == "recorded" || e.Origin == "github-actions" || e.Origin == "gitlab-ci" || e.Origin == "external"
	}
	for _, review := range row.ManualHistory {
		external = external || review.Current && review.Result == "PASSED"
	}
	if direct && external {
		s.MixedSupportCriteria++
	}
	if direct {
		s.DirectTestCriteria++
	}
	if external {
		s.ExternalOrManualCriteria++
	}
}
