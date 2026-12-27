package project

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestHistoryModel(t *testing.T) {
	h := historyModel{ProjectID: "project"}
	a, b := historyCriteria(&h)
	if err := h.recordScope("before", "rev1", []string{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := h.recordScope("after", "rev2", []string{b}); err != nil {
		t.Fatal(err)
	}
	one, two := testHistoryCheck(&h, a, "a"), testHistoryCheck(&h, b, "b")
	inv := startHistoryRun(h.ProjectID, "before", []historyCheck{one, two}, 1, time.Unix(1, 0))
	inv.ID = "attempt"
	inv.Run.Partial = true
	inv.Run.Ended = time.Unix(2, 0)
	if err := h.admitRun(inv); err != nil {
		t.Fatal(err)
	}
	h.Processes = map[string]historyProcess{"launch": {RunID: "attempt", Checks: []historyCheck{one, two}}}
	h.Results = map[string]caseObservation{"observed": {ProcessID: "launch", CaseID: "a", Outcome: "FAILED"}}
	context := h.Contexts.retain(h.ProjectID, historyContext{Approval: "approval"})
	h.Evidence = map[string]evidenceLink{"uid": {"observed", a, one.MappingVersion, context, false}}
	manual := h.Mappings.retain(h.ProjectID, historyMapping{CriterionVersion: a, ManualFingerprint: "original"})
	h.Reviews = map[string]historyReview{"review": {"before", a, "rejected", "alice", manual}}
	data, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	restore := func() historyModel {
		var got historyModel
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := restore()
	if err := got.validate(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(h, got) {
		t.Fatalf("history changed: %#v", got)
	}
	shared := restore()
	joint := testHistoryCheck(&shared, b, "a")
	shared.Runs["attempt"].Selection[1] = joint
	shared.Processes["launch"].Checks[1] = joint
	shared.Evidence["second"] = evidenceLink{"observed", b, joint.MappingVersion, context, false}
	if err := shared.validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(historyModel){
		"mixed parent versions": func(m historyModel) {
			parent := m.Requirements.retain(m.ProjectID, requirementVersion{"REQ", "def2"})
			v := m.Criteria.retain(m.ProjectID, criterionVersion{"REQ", parent, "B", "other"})
			m.Scopes["before"] = historyScope{"rev1", []string{a, v}}
		},
		"unknown mapping": func(m historyModel) { m.Runs["attempt"].Selection[1].MappingVersion = "missing" },
		"competing versions": func(m historyModel) {
			c := m.Criteria[a]
			c.ContentDigest = "edited"
			v := m.Criteria.retain(m.ProjectID, c)
			m.Scopes["before"] = historyScope{"rev1", []string{a, v}}
		},
		"duplicate selection": func(m historyModel) {
			r := m.Runs["attempt"]
			r.Selection = append(r.Selection, r.Selection[0])
			m.Runs["attempt"] = r
		},
		"missing process": func(m historyModel) { delete(m.Processes, "launch") },
		"missing result":  func(m historyModel) { delete(m.Results, "observed") },
		"wrong case": func(m historyModel) {
			m.Evidence["uid"] = evidenceLink{"observed", b, two.MappingVersion, context, false}
		},
		"wrong scope": func(m historyModel) { m.Scopes["before"] = m.Scopes["after"]; delete(m.Reviews, "review") },
		"missing review scope": func(m historyModel) {
			delete(m.Runs, "attempt")
			clear(m.Processes)
			clear(m.Results)
			clear(m.Evidence)
			delete(m.Scopes, "before")
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := restore()
			change(m)
			if m.validate() == nil {
				t.Fatal("accepted inconsistent graph")
			}
		})
	}
}
