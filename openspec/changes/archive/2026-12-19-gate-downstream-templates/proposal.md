## Why

`scripts/gate_pilot.py` checks in VeriTrellis CI that `vt gate`, `vt badges` and `vt report` agree on disposable revisions, but the downstream templates in `examples/downstream-js` still decide only from `vt verify` and ignore the committed `release.toml` (issue #48). A project that copies them gets no policy decision and no badges, and its job result can disagree with what `vt gate` would say.

## What Changes

- The shared helper `ci_verify.py` runs `vt gate --policy release.toml --format json` and `vt badges --policy release.toml` after the reports, against the same base, and keeps `vt-gate.json` and `vt-badges/` with the other evidence in the GitHub and GitLab artifacts.
- The gate decides the job: it passes only when the gate exit code, the gate JSON and the gate badge all say PASSED. FAILED and INDETERMINATE fail it.
- Push pipelines now also verify the first parent, so the regression rule has a base. A first commit has no parent and is INDETERMINATE.
- The job summary adds the gate decision and its rules.
- Pilot receipts record the gate decision and gate badge of each real job and require them to agree with the job result. `release.toml` joins the template fingerprint.

## Capabilities

### Modified Capabilities

- ci-self-verification: gate the downstream templates (new CI-010), verify the parent on push (CI-006-02), and require the gate to agree in the regression and recovery receipts (CI-005-01, CI-006-01).

## Impact

`examples/downstream-js` (helper, both templates, README), `scripts/pilot_receipts.py`, a new `scripts/template_gate_pilot.py` with its profile, docs/quality-gates.md, docs/cli/badges.md and docs/self-verification.md. No change to the `vt` binary. Changing the templates invalidates the pilot receipts until the real GitHub and GitLab jobs are repeated.
