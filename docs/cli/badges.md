# vt badges

Export aggregate results for the current revision. The command reads the same evidence as [vt report](report.md).

## Usage

```text
vt badges --output <directory> [--format svg|json|all] [--base <revision>] [--policy <file>] [--report-url <url>]
```

## Arguments and options

| Option | Meaning |
| --- | --- |
| `--output` | Required new directory. Use an ignored or external path to keep the Git worktree clean. |
| `--format` | `all` (default), `svg` or `json`. Every set includes README.md. |
| `--base` | Comparison revision. The report defaults to the first parent. A gate with a regression rule requires an explicit base. |
| `--policy` | Optional TOML file for the [quality gate](gate.md) badge. |
| `--report-url` | HTTPS URL or relative path from the generated README to the corresponding report. |

## Examples

```sh
vt badges --base HEAD^ --format svg --output badges
vt badges --base HEAD^ --policy release.toml --output ../results/badges --report-url ../report.html
```

Publish the directory alongside the report. Image paths are relative to the generated README. Prefix them with the badge directory when copying links to the repository root. JSON files follow the Shields endpoint schema. Serve them from a location accessible to your badge renderer. Use the SVGs directly for private projects.

## Interpretation

| SVG file | What it measures | Example from [the README run](https://github.com/ignaciosp82/VeriTrellis/actions/runs/49768107895) |
| --- | --- | --- |
| `verification.svg` | Overall status of the requirements in this revision | passing |
| `requirements.svg` | Fully verified requirements divided by all requirements | 64/64 |
| `criteria.svg` | Verified acceptance criteria divided by all criteria | 115/115 |
| `direct-tests.svg` | Verified criteria with at least one current passing direct test divided by all criteria | 99/115 = 86.1% |
| `regressions.svg` | Confirmed regressions against the base. Missing comparison evidence prevents a green zero. | unavailable |
| `gate.svg` | Decision from the supplied policy, including any active exceptions | indeterminate |

The three new badge scenarios first appeared in this revision. Their current checks passed and their base results were missing. The [project policy](../../specs/badge-policy.toml) requires both 100% verified requirements and zero regressions. Only the first condition could be confirmed.

Verification passes when every requirement is verified, fails on confirmed failure and otherwise shows incomplete or unknown. Requirements and acceptance criteria use verified counts over all items in scope. Direct tests count verified criteria with passing direct tests over all criteria. This is criterion coverage, independent of line coverage.

Green indicates success, red a confirmed failure, blue an informational percentage and grey incomplete or unavailable results. Missing comparisons and empty denominators show unavailable. The optional gate applies the same thresholds and exceptions as vt gate. Each file contains a label, value and color. The report link is optional.

## Publishing badges in a README

After verification, generate the report and badges in the same clean checkout.
Use a fresh output directory for each publication.

```sh
mkdir -p ../publication
vt report --base HEAD^ --format html > ../publication/report.html
vt badges --base HEAD^ --policy release.toml --output ../publication/badges --report-url ../report.html
```

Open `../publication/badges/README.md` to see the linked images. Each SVG has a
matching JSON file with `schemaVersion`, `label`, `message` and `color`. For
example, a passing verification produces the following endpoint payload.

```json
{"schemaVersion":1,"label":"verification","message":"passing","color":"2E8540"}
```

To refresh this repository's snapshot, download the chosen run's
`vt-self-verification` artifact. Check the six files in `badges/` against
`self-verification.json` and the policy. Update the six static Shields.io URLs
in the root README using the verified labels, values and status colors. Keep
`style=flat` and encode slashes as `%2F` and percent signs as `%25`.
Update the run number, the `[vt-run]` reference and the examples here in
the same commit. The linked run lists
the downloadable HTML report under Artifacts.

## CI artifacts

GitHub Actions publishes the generated directory in the project's vt-self-verification artifact. For GitLab CI, copy [the reusable template](../../examples/badges/gitlab-ci.yml) into the project and include it with `include:local`. Append `- !reference [.vt-badges, script]` to the verification job's script after recording evidence and before propagating its result. Extend `.vt-badges` for artifact collection or merge its paths into existing artifacts. Set VT_BASE and VT_POLICY for comparisons and gates. Use an installed vt build with badges support.

Run verification and badge generation in the same execution environment. A change to the executable or environment fingerprint can make previous results inapplicable. For custom test commands, set `evidence_type = "test"` in the verification profile to include them in the direct test metric.

## Exit codes

0 means the files were written. 1 indicates an invalid option, policy, revision or output failure. Use vt gate to enforce policy in CI.

## Common errors

Choose a fresh output directory for each run. Resolve worktree changes before generating badges. Inspect the JSON report for missing evidence.
