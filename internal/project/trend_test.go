package project

import (
	"reflect"
	"testing"
)

func TestTrendRevisionStates(t *testing.T) {
	names := map[trendKey]string{
		{1, 0}: "REQ-A", {1, 11}: "A-1", {1, 12}: "A-2",
		{2, 0}: "REQ-B", {2, 21}: "B-1",
		{3, 0}: "REQ-C", {3, 31}: "C-1",
		{4, 0}: "REQ-D",
	}
	scope := map[trendKey]bool{}
	for key := range names {
		scope[key] = true
	}
	// Rows arrive newest first, as readTrendEvidence sorts them.
	evidence := []trendRow{
		{criterion: 11, id: 9, selector: "a", profile: "p", result: "ERROR"},
		{criterion: 11, id: 8, selector: "a", profile: "p", result: "PASSED"},
		{criterion: 12, id: 7, manual: true, result: "PASSED"},
		{criterion: 21, id: 6, selector: "b", profile: "p", result: "PASSED"},
		{criterion: 21, id: 5, selector: "b2", profile: "p", result: "FAILED"},
		{criterion: 31, id: 4, selector: "c", profile: "p", result: "SKIPPED"},
		{criterion: 99, id: 3, selector: "z", profile: "p", result: "FAILED"},
	}
	revision := evaluateTrendRevision(trendCommit{hash: "abc"}, ScopeSnapshot, scope, names, evidence)
	states := map[string]string{}
	for _, requirement := range revision.Requirements {
		states[requirement.ID] = requirement.State
	}
	want := map[string]string{"REQ-A": statePartiallyVerified, "REQ-B": stateFailed, "REQ-C": statePartiallyVerified, "REQ-D": trendNoEvidence}
	if !reflect.DeepEqual(states, want) {
		t.Fatalf("states = %v, want %v", states, want)
	}
	if a := revision.Requirements[0]; !reflect.DeepEqual(a.Automated, []int64{9}) || !reflect.DeepEqual(a.Manual, []int64{7}) {
		t.Fatalf("deciding evidence = %+v", a)
	}
	if revision.Total != 4 || revision.Gap || revision.Counts[stateFailed] != 1 || revision.Counts[statePartiallyVerified] != 2 {
		t.Fatalf("unexpected summary: %+v", revision)
	}
}

func TestTrendScopeDifference(t *testing.T) {
	names := map[trendKey]string{{1, 0}: "R1", {1, 11}: "C11", {1, 12}: "C12", {2, 0}: "R2", {2, 21}: "C21"}
	before := map[trendKey]bool{{1, 0}: true, {1, 11}: true}
	after := map[trendKey]bool{{1, 0}: true, {1, 12}: true, {2, 0}: true, {2, 21}: true}
	added := scopeDifference(after, before, names)
	removed := scopeDifference(before, after, names)
	if !reflect.DeepEqual(added, []ScopeChange{{"R1", "C12"}, {"R2", ""}}) || !reflect.DeepEqual(removed, []ScopeChange{{"R1", "C11"}}) {
		t.Fatalf("added %v removed %v", added, removed)
	}
}
