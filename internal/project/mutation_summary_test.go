package project

import "testing"

func TestMutationScoreSummary(t *testing.T) {
	report := func(result string, killed, survived int, current bool) ReportEvidence {
		return ReportEvidence{Result: result, Selector: "src", Current: current, Mutation: &MutationSummary{Killed: killed, Survived: survived}}
	}
	check := func(state string) CheckStatus { return CheckStatus{Selector: "src", State: state} }
	targets := map[string]targetMutation{}
	add := func(name string, c CheckStatus, profile bool, evidence ...ReportEvidence) {
		if state, ok := mutationCheck(c, evidence, profile); ok {
			if known, seen := targets[name]; seen {
				state = known.worst(state)
			}
			targets[name] = state
		}
	}
	// One target mapped to three criteria counts once, with its worst state.
	add("cart", check(stateVerified), true, report("PASSED", 9, 1, true))
	add("cart", check(stateFailed), true, report("FAILED", 1, 1, true))
	add("cart", check(statePending), true, report("FAILED", 0, 9, false))
	// Of two passing reports, the lower score counts.
	add("price", check(stateVerified), true, report("PASSED", 9, 1, true), report("PASSED", 8, 2, true))
	// Without a current report, or with one that could not be judged, the target is incomplete.
	add("api", check(statePending), true)
	add("cli", check(statePending), false, report("ERROR", 5, 0, true))
	// Other evidence for the same selector is not a mutation report.
	add("docs", check(stateVerified), false, ReportEvidence{Result: "PASSED", Selector: "src", Current: true})
	got := summarizeMutations(targets)
	if got.Score == nil || *got.Score != 75 {
		t.Fatalf("score %v, want 75 from 9 of 12", got.Score)
	}
	got.Score = nil
	if want := (MutationScoreSummary{Targets: 4, Passing: 1, Failing: 1, Incomplete: 2, Killed: 9, Survived: 3}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if empty := summarizeMutations(nil); empty != (MutationScoreSummary{}) {
		t.Fatalf("empty summary %+v", empty)
	}
}
