package project

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestHistoryModel(t *testing.T) {
	h := historyModel{
		ProjectID: "project", CurrentScope: "after",
		Scopes:    map[string]historyScope{"before": {"rev1", []string{"v1", "v2"}}, "after": {"rev2", []string{"v2"}}},
		Criteria:  map[string]criterionVersion{"v1": {"REQ", "def1", "A"}, "v2": {"REQ", "def1", "B"}},
		Runs:      map[string]historyRun{"attempt": {Scope: "before", Partial: true, Attempt: 1, Started: time.Unix(1, 0).UTC(), Ended: time.Unix(2, 0).UTC(), Selection: []historyCheck{{"v1", "map1", "a"}, {"v2", "map2", "b"}}}},
		Processes: map[string]string{"launch": "attempt"},
		Results:   map[string]caseObservation{"observed": {"launch", "a", "FAILED"}},
		Evidence:  map[string]evidenceLink{"uid": {"observed", "v1", "map1"}},
		Reviews:   map[string]historyReview{"review": {"before", "v1", "rejected", "alice", "original"}},
	}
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
	shared.Runs["attempt"].Selection[1].CaseID = "a"
	shared.Evidence["second"] = evidenceLink{"observed", "v2", "map2"}
	if err := shared.validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(historyModel){
		"competing versions": func(m historyModel) { m.Criteria["v2"] = criterionVersion{"REQ", "def2", "A"} },
		"duplicate selection": func(m historyModel) {
			r := m.Runs["attempt"]
			r.Selection = append(r.Selection, r.Selection[0])
			m.Runs["attempt"] = r
		},
		"missing process": func(m historyModel) { delete(m.Processes, "launch") },
		"missing result":  func(m historyModel) { delete(m.Results, "observed") },
		"wrong case":      func(m historyModel) { m.Evidence["uid"] = evidenceLink{"observed", "v2", "map2"} },
		"wrong scope":     func(m historyModel) { m.Scopes["before"] = m.Scopes["after"]; delete(m.Reviews, "review") },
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
