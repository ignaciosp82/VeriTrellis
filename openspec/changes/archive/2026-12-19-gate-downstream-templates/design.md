## Context

`ci_verify.py verify` records base and head evidence and writes the plans and reports. Its result came from `vt verify` plus a check that every selected check passed. `vt gate` already defines exit codes 0 (PASSED), 1 (FAILED) and 2 (INDETERMINATE), and `vt badges --policy` renders the same decision as `gate.svg`/`gate.json`.

## Decisions

- **The gate is the job decision.** The helper runs the gate and badges for every pipeline, even when verification failed, so the artifacts always explain the result. The job passes only when the exit code, `vt-gate.json` and `vt-badges/gate.json` agree on PASSED; a disagreement or a missing decision fails it. The old "all selected checks passed" test is dropped: with the template's 100 % policy it is implied, and a project that relaxes its policy gets the result it reviewed.
- **Push compares with the first parent.** `maximum_regressions` needs an explicit base, so without one every push would be INDETERMINATE. Verifying `HEAD^1` on push matches VeriTrellis' own self-verification and makes the published badges meaningful. GitHub already fetches two commits; GitLab fetches full history. A root commit, or a base that `git` cannot resolve, continues without a base and the gate reports INDETERMINATE.
- **Badges link to the report in the same artifact.** The output is `vt-badges/` next to `vt-report.html`, with `--report-url ../vt-report.html`.
- **Policy path.** `--policy` defaults to `release.toml` at the project root; the template ships it.
- **Evidence.** `scripts/template_gate_pilot.py` runs the helper on disposable revisions (first commit, passing change, regression, recovery, push, missing baseline) and compares the job result, gate JSON and gate badge. The receipts of real GitHub and GitLab jobs record the gate decision and badge.

## Risks

- A pull request that adds a mapped check has no base evidence for it, so the template's strict policy reports INDETERMINATE and fails the job. That is the gate's documented meaning; projects can relax or except the rule in `release.toml`.
- Push pipelines run the checks twice. For the pilot that is a few seconds per platform.
- The receipts must be refreshed with real jobs before CI passes again.
