package project

import (
	"strconv"
	"testing"
)

// Include construction and lookup for every distinct command. No subprocesses.
func BenchmarkVerificationGroupSelection(b *testing.B) {
	plans := make([]VerificationPlan, 256)
	for i := range plans {
		plans[i].Approval = strconv.Itoa(i)
		plans[i].Selector = plans[i].Approval
	}
	b.ReportAllocs()
	for b.Loop() {
		s := NewSharedRuns(plans)
		for _, p := range plans {
			if len(s.group(p)) != 1 {
				b.Fatal("unexpected group")
			}
			s.results[p.Approval] = VerificationResult{}
		}
	}
}

func TestVerificationBatchMembership(t *testing.T) {
	a := VerificationPlan{Root: "workspace", Revision: "head", Approval: "a", Selector: "same"}
	b := a
	b.Approval = "b"
	plans := []VerificationPlan{a, b, b}
	s := NewSharedRuns(plans)
	plans[1].Approval = "changed"
	group := s.group(b)
	if len(group) != 2 || group[0].Approval != "b" || group[1].Approval != "a" {
		t.Fatal("lost order, duplicated or changed selection")
	}
	for _, edit := range []func(*VerificationPlan){
		func(p *VerificationPlan) { p.Root = "other" },
		func(p *VerificationPlan) { p.Revision = "other" },
		func(p *VerificationPlan) { p.database = "other" },
	} {
		other := b
		edit(&other)
		if NewSharedRuns([]VerificationPlan{a, other}).group(a) != nil {
			t.Fatal("accepted mixed batch")
		}
	}
	changed := a
	changed.group = &checkGroup{key: "other"}
	if NewSharedRuns([]VerificationPlan{a, changed}).group(a) != nil {
		t.Fatal("conflicting duplicate")
	}
	for _, cached := range []bool{false, true} {
		if cached {
			s.results[a.Approval] = VerificationResult{Outcome: "PASSED"}
		}
		if _, err := s.Execute(t.Context(), changed, changed.Approval); err != errOutsideBatch || s.Runs() != 0 {
			t.Fatal("accepted changed launch", cached, err)
		}
	}
}
