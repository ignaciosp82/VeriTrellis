package project

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHistoryRunIdentity(t *testing.T) {
	h := historyModel{ProjectID: "p"}
	v, _ := historyCriteria(&h)
	if err := h.recordScope("s", "rev", []string{v}); err != nil {
		t.Fatal(err)
	}
	check := testHistoryCheck(&h, v, "case")
	instant := time.Unix(123, 456).UTC()
	var first historyInvocation
	for attempt := 1; attempt <= 3; attempt++ {
		choice := []historyCheck{check}
		inv := startHistoryRun("p", "s", choice, attempt, instant)
		choice[0].CaseID = "mutated"
		inv.Run.Ended = instant
		inv.Run.Partial = attempt == 2
		if err := h.admitRun(inv); err != nil {
			t.Fatal(err)
		}
		if attempt == 1 {
			first = inv
		}
		inv.Run.Selection[0].CaseID = "changed after admission"
		if got := h.Runs[inv.ID]; got.Selection[0] != check || got.Attempt != attempt || got.Partial != (attempt == 2) || len(h.Runs) != attempt {
			t.Fatalf("lost attempt %d: %+v", attempt, got)
		}
	}
	h.Processes = map[string]historyProcess{"proc": {RunID: first.ID, Checks: []historyCheck{check}}}
	h.Results = map[string]caseObservation{"result": {ProcessID: "proc", CaseID: "case", Outcome: "FAILED"}}
	h.Evidence = map[string]evidenceLink{"uid": {"result", v, check.MappingVersion, h.Contexts.retain(h.ProjectID, historyContext{Approval: "approval"}), false}}
	if err := h.validate(); err != nil {
		t.Fatal(err)
	}
	if h.Runs[first.ID].Partial {
		t.Fatal("failed result changed completion")
	}

	first.Run = h.Runs[first.ID]
	data, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	var replay historyInvocation
	if err := json.Unmarshal(data, &replay); err != nil {
		t.Fatal(err)
	}
	replay.Run.Ended = instant.In(time.FixedZone("elsewhere", 3600))
	if err := h.admitRun(replay); err != nil || len(h.Runs) != 3 {
		t.Fatalf("replay: %v", err)
	}
	snapshot := func() string {
		data, err := json.Marshal(h)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := snapshot()
	for name, change := range map[string]func(*historyInvocation){
		"another project":    func(i *historyInvocation) { i.ProjectID = "q" },
		"missing ID":         func(i *historyInvocation) { i.ID = "" },
		"altered attempt":    func(i *historyInvocation) { i.Run.Attempt++ },
		"altered selection":  func(i *historyInvocation) { i.Run.Selection[0].CaseID = "other" },
		"altered scope":      func(i *historyInvocation) { i.Run.Scope = "other" },
		"altered start":      func(i *historyInvocation) { i.Run.Started = instant.Add(-1) },
		"altered end":        func(i *historyInvocation) { i.Run.Ended = instant.Add(1) },
		"altered completion": func(i *historyInvocation) { i.Run.Partial = true },
		"unfinished":         func(i *historyInvocation) { i.ID = "new"; i.Run.Ended = time.Time{} },
		"missing start":      func(i *historyInvocation) { i.ID = "new"; i.Run.Started = time.Time{} },
		"reversed":           func(i *historyInvocation) { i.ID = "new"; i.Run.Ended = instant.Add(-1) },
		"invalid attempt":    func(i *historyInvocation) { i.ID = "new"; i.Run.Attempt = 0 },
		"unknown scope":      func(i *historyInvocation) { i.ID = "new"; i.Run.Scope = "missing" },
		"unknown member":     func(i *historyInvocation) { i.ID = "new"; i.Run.Selection[0].CriterionVersion = "missing" },
	} {
		t.Run(name, func(t *testing.T) {
			var bad historyInvocation
			if err := json.Unmarshal(data, &bad); err != nil {
				t.Fatal(err)
			}
			change(&bad)
			if h.admitRun(bad) == nil || snapshot() != before {
				t.Fatal("invalid admission or mutated history")
			}
		})
	}
}
