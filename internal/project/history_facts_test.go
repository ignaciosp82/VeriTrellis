package project

import (
	"slices"
	"testing"
	"time"
)

func historyCriteria(h *historyModel) (string, string) {
	parent := h.Requirements.retain(h.ProjectID, requirementVersion{"REQ", "body"})
	return h.Criteria.retain(h.ProjectID, criterionVersion{"REQ", parent, "A", "first"}), h.Criteria.retain(h.ProjectID, criterionVersion{"REQ", parent, "B", "second"})
}

func testHistoryCheck(h *historyModel, v, selector string) historyCheck {
	profile := h.Profiles.retain(h.ProjectID, historyProfile{"go", "command"})
	mapping := h.Mappings.retain(h.ProjectID, historyMapping{CriterionVersion: v, ProfileVersion: profile, CaseID: selector})
	return historyCheck{v, mapping, selector}
}

func TestHistoryScopeVersions(t *testing.T) {
	h := historyModel{ProjectID: "project"}
	a, b := historyCriteria(&h)
	edited := h.Criteria[a]
	edited.ContentDigest = "modified"
	next := h.Criteria.retain(h.ProjectID, edited)
	for _, s := range []struct {
		id      string
		members []string
	}{
		{"added", []string{a, b}}, {"edit", []string{next, b}}, {"retire", []string{b}}, {"empty", nil}, {"restore", []string{a, b}},
	} {
		if err := h.recordScope(s.id, s.id, s.members); err != nil {
			t.Fatal(err)
		}
	}
	original, _ := historyCriteria(&h)
	if original != a || len(h.Criteria) != 3 || !slices.Contains(h.Scopes["added"].Members, a) || slices.Contains(h.Scopes["edit"].Members, a) || !slices.Contains(h.Scopes["edit"].Members, next) || slices.Contains(h.Scopes["retire"].Members, a) || !slices.Equal(h.Scopes["added"].Members, h.Scopes["restore"].Members) {
		t.Fatal("lost membership")
	}
	if _, ok := h.Scopes["missing"]; ok {
		t.Fatal("invented import")
	}
	if empty, ok := h.Scopes["empty"]; !ok || len(empty.Members) != 0 {
		t.Fatal("lost empty import")
	}
	if err := h.recordScope("added", "added", []string{b, a}); err != nil || h.CurrentScope != "restore" {
		t.Fatal("replay changed scope")
	}
	if h.recordScope("added", "added", nil) == nil {
		t.Fatal("accepted conflicting import")
	}
	check := testHistoryCheck(&h, a, "case")
	inv := startHistoryRun(h.ProjectID, "restore", []historyCheck{check}, 1, time.Unix(1, 0))
	inv.Run.Ended = inv.Run.Started
	if err := h.admitRun(inv); err != nil {
		t.Fatal(err)
	}
	if len(h.Scopes["restore"].Members) != 2 || len(h.Runs[inv.ID].Selection) != 1 {
		t.Fatal("unselected member lost")
	}
	if err := h.validate(); err != nil {
		t.Fatal(err)
	}
}

func mixedHistory(t *testing.T) historyModel {
	t.Helper()
	return mixedProjectHistory(t, "project")
}

func mixedProjectHistory(t *testing.T, project string) historyModel {
	t.Helper()
	h := historyModel{ProjectID: project}
	a, b := historyCriteria(&h)
	if err := h.recordScope("scope", "rev", []string{a, b}); err != nil {
		t.Fatal(err)
	}
	checks := []historyCheck{testHistoryCheck(&h, a, "shared"), testHistoryCheck(&h, b, "shared"), testHistoryCheck(&h, a, "failed"), testHistoryCheck(&h, b, "missing")}
	inv := startHistoryRun(h.ProjectID, "scope", checks, 1, time.Unix(1, 0))
	inv.ID = "run"
	inv.Run.Ended = time.Unix(3, 0)
	if err := h.admitRun(inv); err != nil {
		t.Fatal(err)
	}
	h.Processes = map[string]historyProcess{"launch": {"run", checks, 2 * time.Second, 1}}
	duration := time.Millisecond
	h.Results = map[string]caseObservation{"pass": {&duration, "launch", "shared", "PASSED"}, "fail": {nil, "launch", "failed", "FAILED"}}
	context := h.Contexts.retain(h.ProjectID, historyContext{"local", "portable", "strict"})
	h.Evidence = make(map[string]evidenceLink)
	for i, id := range []string{"one", "two", "three"} {
		check := checks[i]
		result := "pass"
		if i == 2 {
			result = "fail"
		}
		h.Evidence[id] = evidenceLink{result, check.CriterionVersion, check.MappingVersion, context, i != 0}
	}
	manual := h.Mappings.retain(h.ProjectID, historyMapping{CriterionVersion: a, ManualFingerprint: "manual"})
	h.Reviews = map[string]historyReview{"review": {"scope", a, "accepted", "alice", manual}}
	if err := h.validate(); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHistoryProcesses(t *testing.T) {
	h := mixedHistory(t)
	elapsed, err := h.processTime("run")
	if err != nil || elapsed != 2*time.Second || h.Results["fail"].Duration != nil || h.Results[h.Evidence["three"].ResultID].Outcome != "FAILED" || len(h.Evidence) != 3 {
		t.Fatalf("incorrect grouped attribution %v %v", elapsed, err)
	}
	for name, change := range map[string]func(historyModel){
		"invalid outcome":   func(m historyModel) { r := m.Results["pass"]; r.Outcome = "invalid"; m.Results["pass"] = r },
		"negative duration": func(m historyModel) { p := m.Processes["launch"]; p.Duration = -1; m.Processes["launch"] = p },
		"omitted link":      func(m historyModel) { delete(m.Evidence, "two") },
		"invented pass": func(m historyModel) {
			c := m.Runs["run"].Selection[3]
			m.Evidence["invented"] = evidenceLink{"pass", c.CriterionVersion, c.MappingVersion, m.Evidence["one"].ContextVersion, false}
		},
		"duplicate observation": func(m historyModel) { m.Results["extra"] = m.Results["pass"] },
		"wrong process":         func(m historyModel) { r := m.Results["pass"]; r.ProcessID = "unknown"; m.Results["pass"] = r },
		"duplicate attribution": func(m historyModel) { m.Evidence["copy"] = m.Evidence["one"] },
	} {
		t.Run(name, func(t *testing.T) {
			m := mixedHistory(t)
			change(m)
			if m.validate() == nil {
				t.Fatal("invalid observation accepted")
			}
		})
	}
}

func TestHistoryContextVersions(t *testing.T) {
	h := mixedHistory(t)
	saved := historyContext{"local", "portable", "strict"}
	local := h.Evidence["one"].MappingVersion
	original := h.Mappings[local]
	modified := original
	modified.ProfileVersion = h.Profiles.retain(h.ProjectID, historyProfile{"go", "changed"})
	changed := h.Mappings.retain(h.ProjectID, modified)
	reverted := h.Profiles.retain(h.ProjectID, historyProfile{"go", "command"})
	if changed == local || reverted != original.ProfileVersion || len(h.Profiles) != 2 || h.Mappings.retain(h.ProjectID, original) != local || h.Contexts.retain(h.ProjectID, saved) != h.Evidence["one"].ContextVersion {
		t.Fatal("version reuse")
	}
	if !h.matchesEvidence("one", "rev", local, saved, matchStrict) || h.matchesEvidence("one", "later", local, saved, matchStrict) || h.matchesEvidence("one", "rev", changed, saved, matchStrict) {
		t.Fatal("stale or changed profile")
	}
	imported := h.Evidence["two"].MappingVersion
	other := historyContext{"different", "portable", "other"}
	if !h.matchesEvidence("two", "rev", imported, other, matchPortable) || h.matchesEvidence("two", "rev", imported, other, matchStrict) || !h.matchesEvidence("two", "rev", imported, saved, matchStrict) || h.matchesEvidence("one", "rev", local, other, matchPortable) {
		t.Fatal("incorrect matching mode")
	}
	manual := h.Reviews["review"].MappingVersion
	different := h.Mappings[manual]
	different.ManualFingerprint = "changed"
	if !h.matchesReview("review", "rev", manual) || h.matchesReview("review", "later", manual) || h.matchesReview("review", "rev", h.Mappings.retain(h.ProjectID, different)) {
		t.Fatal("manual identity lost")
	}
	if err := h.validate(); err != nil {
		t.Fatal(err)
	}
	delete(h.Profiles, reverted)
	if h.validate() == nil {
		t.Fatal("accepted missing profile")
	}
}
