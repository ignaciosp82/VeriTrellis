## 1. Templates
- [x] 1.1 Run `vt gate` and `vt badges` in `ci_verify.py` and decide the job from the gate
- [x] 1.2 Verify the first parent on push and continue without a base when none exists
- [x] 1.3 Add the gate decision to the job summary
- [x] 1.4 Keep `vt-gate.json` and `vt-badges/` in the GitHub and GitLab artifacts

## 2. Validation
- [x] 2.1 Unit tests for the gate agreement, the summary and the base per pipeline mode
- [x] 2.2 `scripts/template_gate_pilot.py` with profile and mapping for CI-010-01
- [x] 2.3 Record and require the gate decision and badge in pilot receipts; add `release.toml` to the fingerprint
- [ ] 2.4 Repeat the GitHub and GitLab pilot jobs and capture the receipts

## 3. Documentation
- [x] 3.1 Template README, quality gates, badges and self-verification pages
