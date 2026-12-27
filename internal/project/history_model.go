package project

import (
	"fmt"
	"time"
)

// historyModel holds one project's facts. Map keys identify records within
// the project and record kind. No provider or wire encoding is implied.
type historyModel struct {
	ProjectID, CurrentScope string
	Scopes                  map[string]historyScope
	Criteria                versions[criterionVersion]
	Requirements            versions[requirementVersion]
	Profiles                versions[historyProfile]
	Mappings                versions[historyMapping]
	Contexts                versions[historyContext]
	Runs                    map[string]historyRun
	Processes               map[string]historyProcess
	Results                 map[string]caseObservation
	Evidence                map[string]evidenceLink
	Reviews                 map[string]historyReview
}

type historyScope struct {
	Revision string
	Members  []string // criterion version IDs
}

type criterionVersion struct {
	RequirementID, RequirementVersion, CriterionID, ContentDigest string
}

type historyRun struct {
	Scope          string
	Partial        bool
	Attempt        int
	Started, Ended time.Time
	Selection      []historyCheck
}

type historyCheck struct {
	CriterionVersion, MappingVersion, CaseID string
}

type historyProcess struct {
	RunID    string
	Checks   []historyCheck
	Duration time.Duration
	ExitCode int
}

type caseObservation struct {
	Duration                   *time.Duration
	ProcessID, CaseID, Outcome string
}

type evidenceLink struct {
	ResultID, CriterionVersion, MappingVersion, ContextVersion string
	Imported                                                   bool
}

type historyReview struct {
	Scope, CriterionVersion, Decision, Reviewer, MappingVersion string
}

func (h historyModel) validate() error {
	if h.ProjectID == "" || h.Scopes[h.CurrentScope].Revision == "" {
		return fmt.Errorf("missing project or current scope")
	}
	if err := h.validateVersions(); err != nil {
		return err
	}
	for id, c := range h.Criteria {
		if id == "" || c.RequirementID == "" || c.RequirementVersion == "" || c.CriterionID == "" || c.ContentDigest == "" || h.Requirements[c.RequirementVersion].ID != c.RequirementID {
			return fmt.Errorf("invalid criterion version %q", id)
		}
	}
	members := make(map[string]map[string]bool)
	for id, s := range h.Scopes {
		if id == "" || s.Revision == "" {
			return fmt.Errorf("invalid scope %q", id)
		}
		index, err := h.membership(s)
		if err != nil {
			return err
		}
		members[id] = index
	}
	selected := make(map[string]map[historyCheck]bool)
	for id, r := range h.Runs {
		index, err := r.index(id, members[r.Scope], h.Mappings)
		if err != nil {
			return err
		}
		selected[id] = index
	}
	if err := h.validateProcesses(selected); err != nil {
		return err
	}
	for id, r := range h.Reviews {
		if id == "" || !members[r.Scope][r.CriterionVersion] || r.Decision == "" || r.Reviewer == "" || h.Mappings[r.MappingVersion].ManualFingerprint == "" || h.Mappings[r.MappingVersion].CriterionVersion != r.CriterionVersion {
			return fmt.Errorf("invalid review %q", id)
		}
	}
	return nil
}
