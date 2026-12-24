package project

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const (
	minimumVerified    = "minimum_verified_percentage"
	maximumRegressions = "maximum_regressions"
)

// GenerateGateReport leaves ordinary report evolution untouched. Only policy
// consumers can disregard proven changes to the comparison scope.
func GenerateGateReport(ctx context.Context, root, base string) (VerificationReport, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationReport{}, err
	}
	commit, err := resolveCommit(ctx, root, cmp.Or(base, cfg.Git.BaseRevision, "HEAD^"))
	if err != nil {
		// Preserve report handling of optional bases and initial commits.
		return GenerateReport(ctx, root, base)
	}
	var membership map[trendKey]bool
	items, err := readCheckedRequirements(ctx, root, cfg.Storage.Database, false, nil, func(conn *sql.Conn, version int) error {
		snapshots, err := readSnapshots(ctx, conn, version, []string{commit})
		membership = snapshots[commit]
		return err
	})
	if err != nil {
		return VerificationReport{}, err
	}
	report, err := reportFromRequirements(ctx, root, base, cfg, items)
	if err != nil || report.Comparison == nil || report.Comparison.Base != commit {
		return report, err
	}
	_, err = separateVerifiedScope(ctx, root, cfg, items, membership, &report)
	return report, err
}

type GatePolicy struct {
	Rules struct {
		Minimum *int `toml:"minimum_verified_percentage"`
		Maximum *int `toml:"maximum_regressions"`
	} `toml:"quality_gates"`
	Exceptions []GateException `toml:"exceptions"`
}

type GateException struct {
	Rule    string    `toml:"rule" json:"rule"`
	Owner   string    `toml:"owner" json:"owner"`
	Reason  string    `toml:"reason" json:"reason"`
	Expires time.Time `toml:"expires" json:"expires"`
}

func ReadGatePolicy(reader io.Reader) (GatePolicy, error) {
	var p GatePolicy
	data, err := io.ReadAll(reader)
	if err != nil {
		return p, err
	}
	if err := toml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, byteOrderMark))).DisallowUnknownFields().Decode(&p); err != nil {
		if unknown, ok := errors.AsType[*toml.StrictMissingError](err); ok {
			return p, fmt.Errorf("unsupported setting %s", strings.Join(unknown.Errors[0].Key(), "."))
		}
		return p, err
	}
	min, max := p.Rules.Minimum, p.Rules.Maximum
	if min == nil && max == nil {
		return p, errors.New("configure at least one rule in [quality_gates]")
	}
	if min != nil && (*min < 0 || *min > 100) {
		return p, errors.New("minimum_verified_percentage must be between 0 and 100")
	}
	if max != nil && *max < 0 {
		return p, errors.New("maximum_regressions must be nonnegative")
	}
	seen := map[string]bool{}
	for _, e := range p.Exceptions {
		enabled := e.Rule == minimumVerified && min != nil || e.Rule == maximumRegressions && max != nil
		if !enabled || seen[e.Rule] || strings.TrimSpace(e.Owner) == "" || strings.TrimSpace(e.Reason) == "" || e.Expires.IsZero() {
			return p, fmt.Errorf("invalid or duplicate exception for %q: require an enabled rule, owner, reason and expiry", e.Rule)
		}
		seen[e.Rule] = true
	}
	return p, nil
}

type GateDecision struct {
	Revision    string     `json:"revision"`
	Base        string     `json:"base,omitempty"`
	EvaluatedAt time.Time  `json:"evaluated_at"`
	Result      string     `json:"result"`
	Rules       []GateRule `json:"rules"`
}
type GateRule struct {
	Name      string         `json:"name"`
	Threshold int            `json:"threshold"`
	Observed  *float64       `json:"observed"`
	Result    string         `json:"result"`
	Reason    string         `json:"reason,omitempty"`
	Exception *GateException `json:"exception,omitempty"`
	Waived    bool           `json:"waived"`
}

func (p GatePolicy) Evaluate(report VerificationReport, explicitBase bool, now time.Time) GateDecision {
	d := GateDecision{Revision: report.Revision, EvaluatedAt: now.UTC(), Result: "PASSED"}
	if limit := p.Rules.Minimum; limit != nil {
		rule := GateRule{Name: minimumVerified, Threshold: *limit}
		total := len(report.Requirements)
		verified := report.Summary.RequirementStates[stateVerified]
		switch {
		case report.ContextIssue != "":
			rule.Reason = report.ContextIssue
		case total == 0:
			rule.Reason = "no requirements"
		case report.Summary.CriterionStates[statePending] > 0 || verified+report.Summary.RequirementStates[stateFailed] != total:
			rule.Reason = "incomplete requirement evidence"
		default:
			percentage := 100 * float64(verified) / float64(total)
			rule.Observed = &percentage
			if 100*verified < *limit*total {
				rule.Result = "FAILED"
			}
		}
		d.Rules = append(d.Rules, rule)
	}
	if limit := p.Rules.Maximum; limit != nil {
		rule := GateRule{Name: maximumRegressions, Threshold: *limit}
		switch {
		case !explicitBase:
			rule.Reason = "maximum_regressions requires --base"
		case report.Comparison == nil || report.Evolution == nil || len(report.Comparison.Checks) == 0:
			rule.Reason = "no comparable checks"
		default:
			d.Base = report.Comparison.Base
			count := float64(report.Summary.ConfirmedRegressions)
			rule.Observed = &count
			if report.Summary.ConfirmedRegressions > *limit {
				rule.Result = "FAILED"
			}
			if len(report.Comparison.Removed) > 0 {
				rule.Reason = "incomplete comparison: " + report.Comparison.Removed[0].String()
			}
			for _, group := range report.Evolution.Requirements {
				for _, change := range group.Changes {
					if change.Kind == "automated" && change.State != "REGRESSION" && change.State != "FIXED" {
						rule.Reason = "incomplete comparison for " + group.ID + " / " + change.Criterion
					}
				}
			}
		}
		d.Rules = append(d.Rules, rule)
	}
	for i := range d.Rules {
		rule := &d.Rules[i]
		for j := range p.Exceptions {
			if p.Exceptions[j].Rule == rule.Name {
				rule.Exception = &p.Exceptions[j]
			}
		}
		switch {
		case rule.Result == "FAILED":
			rule.Waived = rule.Exception != nil && now.Before(rule.Exception.Expires)
			if !rule.Waived {
				d.Result = "FAILED"
				continue
			}
		case rule.Reason == "":
			rule.Result = "PASSED"
		default:
			rule.Result = "INDETERMINATE"
		}
		if rule.Reason != "" && d.Result != "FAILED" {
			d.Result = "INDETERMINATE"
		}
	}
	return d
}
