package project

import (
	"fmt"
	"time"
	"unicode/utf8"
)

// processTime sums launch costs. Cases may overlap and multiple criteria may
// consume the same observation, so neither contributes to this total.
func (h historyModel) processTime(run string) (time.Duration, error) {
	if _, ok := h.Runs[run]; !ok {
		return 0, fmt.Errorf("unknown run %q", run)
	}
	var total time.Duration
	for _, p := range h.Processes {
		if p.RunID != run {
			continue
		}
		if p.Duration < 0 || total+p.Duration < total {
			return 0, fmt.Errorf("invalid process time")
		}
		total += p.Duration
	}
	return total, nil
}

func validHistoryOutcome(outcome string) bool {
	switch outcome {
	case "PASSED", "FAILED", "SKIPPED", "TIMEOUT", "ERROR":
		return true
	}
	return false
}

func (h historyModel) validateProcesses(selected map[string]map[historyCheck]bool) error {
	type assignment struct {
		Run   string
		Check historyCheck
	}
	checks := 0
	for _, p := range h.Processes {
		checks += len(p.Checks)
	}
	limit := 0
	for _, selection := range selected {
		limit += len(selection)
	}
	checks = min(checks, limit)
	owner := make(map[assignment]string, checks)
	observations := make(map[[2]string]string, checks)
	for id, p := range h.Processes {
		if id == "" || !utf8.ValidString(id) || p.Duration < 0 || len(p.Checks) == 0 {
			return fmt.Errorf("invalid process %q", id)
		}
		for _, check := range p.Checks {
			key := assignment{p.RunID, check}
			if !selected[p.RunID][check] || owner[key] != "" {
				return fmt.Errorf("invalid process assignment %q", id)
			}
			owner[key] = id
			observations[[2]string{id, check.CaseID}] = ""
		}
	}
	for id, r := range h.Results {
		key := [2]string{r.ProcessID, r.CaseID}
		if !validHistoryOutcome(r.Outcome) {
			return fmt.Errorf("unknown outcome for %q", id)
		}
		prior, expected := observations[key]
		if id == "" || !utf8.ValidString(id) || !expected || prior != "" || (r.Duration != nil && *r.Duration < 0) {
			return fmt.Errorf("invalid observation %q", id)
		}
		observations[key] = id
	}
	linked := make(map[assignment]bool, min(checks, len(h.Evidence)))
	for uid, link := range h.Evidence {
		result, ok := h.Results[link.ResultID]
		run := h.Processes[result.ProcessID].RunID
		key := assignment{run, historyCheck{link.CriterionVersion, link.MappingVersion, result.CaseID}}
		_, contextOK := h.Contexts[link.ContextVersion]
		if uid == "" || !utf8.ValidString(uid) || !ok || !contextOK || owner[key] != result.ProcessID || linked[key] {
			return fmt.Errorf("invalid evidence %q", uid)
		}
		linked[key] = true
	}
	for key, process := range owner {
		if observations[[2]string{process, key.Check.CaseID}] != "" && !linked[key] {
			return fmt.Errorf("missing evidence for observed case %q", key.Check.CaseID)
		}
	}
	return nil
}
