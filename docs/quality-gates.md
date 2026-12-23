# Quality gates

Commit a policy such as [release.toml](../examples/downstream-js/release.toml).
Run the following in a clean checkout after
recording both revisions' evidence in the same project database.

```sh
vt gate --policy release.toml --base HEAD~1 --format json
```

Set either or both integer limits under `[quality_gates]`. The minimum verified
percentage (0–100) uses all imported requirements and compares before rounding.
Pending criteria or an empty scope make this metric unavailable.
`maximum_regressions` counts confirmed automated check regressions and requires
an explicit base. Missing or incomparable evidence makes that comparison
incomplete. A confirmed excess still fails the rule.

## Changes in scope

The regression rule and both badges use the [release verification proof](cli/release-verify.md#verified-scope-changes).
Import the requirements at the exact base commit before verifying the target in the same database.

- A passing check on a stable criterion absent from the base import is an addition. A missing test result alone cannot establish this.
- A revised criterion needs two passes. Restoring the original criterion definition must reproduce the base evidence context.
- Missing evidence on existing checks, incompatible execution contexts and unexplained removals keep the comparison incomplete. A confirmed unwaived violation still wins.

For example, adding five criteria with eight passing checks to a fully passing comparison yields green `0` and `passed` under the [project policy](../verification/badge-policy.toml). The raw report still shows which checks had no base evidence.

| Exit | Decision |
| --- | --- |
| 0 | PASSED, all rules satisfied or waived |
| 1 | FAILED, at least one confirmed unwaived violation |
| 2 | INDETERMINATE, required evidence or comparison base missing |
| 3 | Command error, such as invalid TOML or an invalid revision |

Omit `--format json` for text. Both formats show thresholds and observations.
Each rule allows one optional exception. Append a table like this to the policy.

```toml
[[exceptions]]
rule = "maximum_regressions"
owner = "release-team"
reason = "Known failure tracked in issue 123"
expires = 2026-01-01T00:00:00Z
```

This example has expired. Before expiry, a violation retains its failed result
with `waived=true`. Evidence gaps still prevent approval. Review policy changes
in CI alongside the code. The gate reads existing evidence without running tests.

## CI workflow

Use the [gate command](cli/gate.md) after collecting evidence. Save the JSON and the process exit code even on failure. Block promotion on any nonzero code. A confirmed unwaived violation takes precedence over an incomplete rule.

The [downstream templates](../examples/downstream-js/) do this for GitHub Actions and GitLab CI: they save `vt-gate.json` and the badges with the reports and pass the job only on `PASSED`. [scripts/template_gate_pilot.py](../scripts/template_gate_pilot.py) checks that the job, the gate JSON and the gate badge agree for a passing change, a regression, a recovery, a push, a missing baseline and a first commit.

The [JavaScript pilot](../scripts/gate_pilot.py) uses a minimum of 100 percent and a maximum of zero regressions. Removing the negative-discount guard yields one regression. Restoring it produces full coverage and zero regressions. A run before verification returns exit 2.

## Release candidates

[vt release verify](cli/release-verify.md) applies the same policy to a release candidate and its previous release. For a release, verified additions and revised criteria with matching historical evidence are [reported separately](cli/release-verify.md#verified-scope-changes) from regression gaps. Rules the policy omits default to 100 percent verified and zero regressions, and missing evidence at the candidate blocks approval even when a rule is waived.
