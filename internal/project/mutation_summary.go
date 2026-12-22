package project

// MutationScoreSummary counts the files and directories checked by
// mutation-json profiles at the report revision. A target mapped to several
// criteria counts once, with its worst state: failing, then incomplete, then
// passing.
type MutationScoreSummary struct {
	Targets int `json:"targets"`
	// Passing targets have a current complete report at or above the minimum score.
	Passing int `json:"passing"`
	// Failing targets have a current complete report below the minimum score.
	Failing int `json:"failing"`
	// Incomplete targets have no current report or only one that could not be judged.
	Incomplete int `json:"incomplete"`
	// Killed and Survived add up the mutants of the passing and failing targets.
	Killed   int `json:"killed"`
	Survived int `json:"survived"`
	// Score is killed / (killed + survived) as a percentage, or null when unknown.
	Score *float64 `json:"score"`
}

// targetMutation is the state of one mutated target: 0 passing, 1 incomplete,
// 2 failing.
type targetMutation struct{ rank, killed, survived int }

func (a targetMutation) worst(b targetMutation) targetMutation {
	if b.rank != a.rank {
		if b.rank > a.rank {
			return b
		}
		return a
	}
	// Of two reports in the same state, keep the one with the lower score.
	if b.killed*(a.killed+a.survived) < a.killed*(b.killed+b.survived) || a.killed+a.survived == 0 {
		return b
	}
	return a
}

// mutationCheck classifies a check as mutation testing when a mutation-json
// profile handles its selector or it has a current mutation report.
func mutationCheck(check CheckStatus, evidence []ReportEvidence, profile bool) (targetMutation, bool) {
	incomplete := targetMutation{rank: 1}
	var failed, passed *targetMutation
	found := false
	keep := func(slot **targetMutation, rank int, m *MutationSummary) {
		state := targetMutation{rank, m.Killed, m.Survived}
		if *slot != nil {
			state = (**slot).worst(state)
		}
		*slot = &state
	}
	for _, item := range evidence {
		if !item.Current || item.Mutation == nil || item.Selector != check.Selector {
			continue
		}
		found = true
		switch item.Result {
		case "FAILED":
			keep(&failed, 2, item.Mutation)
		case "PASSED":
			keep(&passed, 0, item.Mutation)
		}
	}
	switch {
	case failed != nil:
		return *failed, true
	case passed != nil && check.State == stateVerified:
		return *passed, true
	}
	return incomplete, found || profile
}

func summarizeMutations(targets map[string]targetMutation) MutationScoreSummary {
	summary := MutationScoreSummary{Targets: len(targets)}
	for _, target := range targets {
		switch target.rank {
		case 0:
			summary.Passing++
		case 1:
			summary.Incomplete++
		default:
			summary.Failing++
		}
		summary.Killed += target.killed
		summary.Survived += target.survived
	}
	summary.Score = mutationScore(summary.Killed, summary.Survived)
	return summary
}
