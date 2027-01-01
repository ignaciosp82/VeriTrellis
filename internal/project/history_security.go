package project

import (
	"context"
	"errors"
)

// HistorySecurity reports only observable local properties and explicit limits.
type HistorySecurity struct {
	Provider string           `json:"provider"`
	Controls []HistoryControl `json:"controls"`
}

type HistoryControl struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func ReadHistorySecurity(ctx context.Context, root string) (HistorySecurity, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return HistorySecurity{}, errors.New("cannot inspect history configuration")
	}
	d, err := readHistoryDiagnostics(ctx, root, cfg, false)
	if err != nil {
		return HistorySecurity{}, errors.New("cannot inspect history headers; check database access, schema and integrity")
	}
	headers := "unknown"
	if d.Runs > 0 {
		headers = "passed"
	}
	policy := "unknown"
	switch err := checkCommittedPolicy(ctx, root, cfg); {
	case errors.Is(err, errPolicyMismatch):
		policy = "failed"
	case err == nil:
		policy = "passed"
	}
	if err := ctx.Err(); err != nil {
		return HistorySecurity{}, err
	}
	trust := "unconfigured"
	if cfg.Project.ID != "" && len(cfg.Evidence.Trust.Keys) > 0 {
		trust = "configured"
	}
	return HistorySecurity{Provider: d.Provider, Controls: []HistoryControl{
		{"snapshot_read", "passed"}, {"run_headers", headers}, {"committed_policy_match", policy}, {"bundle_trust", trust},
		{"filesystem_permissions", "unknown"}, {"key_protection", "unknown"},
		{"remote_transport", "unsupported"}, {"provider_authorization", "unsupported"},
		{"signed_history", "unsupported"}, {"rollback_detection", "unsupported"}, {"provider_audit", "unsupported"},
	}}, nil
}
