package project

import "fmt"

// historyModel holds one project's facts. Map keys identify records within
// the project and record kind. No provider or wire encoding is implied.
type historyModel struct {
	ProjectID, CurrentScope string
	Scopes                  map[string]historyScope
	Criteria                map[string]criterionVersion
	Runs                    map[string]historyRun
	Processes               map[string]string // process ID to run ID
	Results                 map[string]caseObservation
	Evidence                map[string]evidenceLink
	Reviews                 map[string]historyReview
}

type historyScope struct {
	Revision string
	Members  []string // criterion version IDs
}

type criterionVersion struct {
	RequirementID, RequirementVersion, CriterionID string
}

type historyRun struct {
	Scope     string
	Partial   bool
	Selection []historyCheck
}

type historyCheck struct {
	CriterionVersion, MappingVersion, CaseID string
}

type caseObservation struct {
	ProcessID, CaseID, Outcome string
}

type evidenceLink struct {
	ResultID, CriterionVersion, MappingVersion string
}

type historyReview struct {
	Scope, CriterionVersion, Decision, Reviewer, Fingerprint string
}

func (h historyModel) validate() error {
	if h.ProjectID == "" || h.Scopes[h.CurrentScope].Revision == "" {
		return fmt.Errorf("missing project or current scope")
	}
	for id, c := range h.Criteria {
		if id == "" || c.RequirementID == "" || c.RequirementVersion == "" || c.CriterionID == "" {
			return fmt.Errorf("invalid criterion version %q", id)
		}
	}
	members := make(map[string]map[string]bool)
	for id, s := range h.Scopes {
		members[id] = make(map[string]bool, len(s.Members))
		if id == "" || s.Revision == "" {
			return fmt.Errorf("invalid scope %q", id)
		}
		logical := make(map[[2]string]bool, len(s.Members))
		for _, member := range s.Members {
			c, ok := h.Criteria[member]
			key := [2]string{c.RequirementID, c.CriterionID}
			if !ok || logical[key] {
				return fmt.Errorf("invalid or duplicate criterion %q in scope %q", member, id)
			}
			logical[key] = true
			members[id][member] = true
		}
	}
	selected := make(map[string]map[historyCheck]bool)
	for id, r := range h.Runs {
		selected[id] = make(map[historyCheck]bool, len(r.Selection))
		_, ok := h.Scopes[r.Scope]
		if id == "" || !ok {
			return fmt.Errorf("invalid run %q", id)
		}
		for _, check := range r.Selection {
			if selected[id][check] {
				return fmt.Errorf("duplicate selection in run %q", id)
			}
			selected[id][check] = true
			if check.MappingVersion == "" || check.CaseID == "" || !members[r.Scope][check.CriterionVersion] {
				return fmt.Errorf("invalid selection in run %q", id)
			}
		}
	}
	for id, run := range h.Processes {
		if _, ok := h.Runs[run]; id == "" || !ok {
			return fmt.Errorf("invalid process %q", id)
		}
	}
	for id, result := range h.Results {
		if _, ok := h.Processes[result.ProcessID]; id == "" || !ok || result.CaseID == "" || result.Outcome == "" {
			return fmt.Errorf("invalid observation %q", id)
		}
	}
	for uid, link := range h.Evidence {
		result, ok := h.Results[link.ResultID]
		run := h.Processes[result.ProcessID]
		check := historyCheck{link.CriterionVersion, link.MappingVersion, result.CaseID}
		if uid == "" || !ok || !selected[run][check] {
			return fmt.Errorf("unselected or missing observation for evidence %q", uid)
		}
	}
	for id, r := range h.Reviews {
		if id == "" || !members[r.Scope][r.CriterionVersion] || r.Decision == "" || r.Reviewer == "" || r.Fingerprint == "" {
			return fmt.Errorf("invalid review %q", id)
		}
	}
	return nil
}
