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

| SVG file | What it measures | Example from [run 49768107895](https://github.com/ignaciosp82/VeriTrellis/actions/runs/49768107895) |
| --- | --- | --- |
| `verification.svg` | Overall status of the requirements in this revision | passing |
| `requirements.svg` | Fully verified requirements divided by all requirements | 64/64 |
| `criteria.svg` | Verified acceptance criteria divided by all criteria | 115/115 |
| `direct-tests.svg` | Verified criteria with at least one current passing direct test divided by all criteria | 99/115 = 86.1% |
| `regressions.svg` | Confirmed regressions against the base. Missing comparison evidence prevents a green zero. | unavailable |
| `security.svg` | Current [dependency scans](../dependency-scanning.md#show-it-as-a-badge): compliant, policy violations, incomplete or unavailable | unavailable |
| `mutation.svg` | Current [mutation score](../configuration.md#mutation-reports): killed / (killed + survived) over all mutated targets, incomplete or unavailable | not included |
| `gate.svg` | Decision from the supplied policy, including any active exceptions | indeterminate |

The example predates the native Go scan, so security was unavailable in that run. Today the project scans its Go module with `govulncheck`. The three new badge scenarios first appeared in this revision. Their current checks passed and their base results were missing. The [project policy](../../verification/badge-policy.toml) requires both 100% verified requirements and zero regressions. Only the first condition could be confirmed.

Verification passes when every requirement is verified, fails on confirmed failure and otherwise shows incomplete or unknown. Requirements and acceptance criteria use verified counts over all items in scope. Direct tests count verified criteria with passing direct tests over all criteria. This is criterion coverage, independent of line coverage.

Green indicates success, red a confirmed failure, blue an informational percentage and grey incomplete or unavailable results. Missing comparisons and empty denominators show unavailable. [Proven additions and revisions](../quality-gates.md#changes-in-scope) do not prevent a green zero. Unresolved removals and evidence gaps still do. The security badge counts each OSV lockfile and Go module once. It is green only when all of them have a current complete scan without violations, red with the number of violating findings when any current scan fails, and grey (incomplete) while a target lacks a current scan or has only a broken one. The mutation badge adds up the killed and survived mutants of each file or directory with a `mutation-json` profile. It is green with the score only when all of them have a current report at or above the minimum, red with the score of the judged ones when any is below it, and grey (incomplete) otherwise. The optional gate applies the same thresholds and exceptions as vt gate. Each file contains a label, value and color. The report link is optional.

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

## Live badges with GitHub Pages

This repository publishes its own badges this way. The README points each image
once at a fixed Shields.io endpoint URL, and CI replaces the JSON behind it.
Nothing is committed back to the repository, so the README never goes stale and
CI never triggers itself.

1. In the repository settings, open **Pages** and set **Source** to **GitHub Actions**.
2. Add a job that runs only on pushes to the default branch, after verification
   succeeds. It copies the report to `report.html` and the badge directory to
   `badges/` and uploads them with `actions/upload-pages-artifact`. Deploy them
   with `actions/deploy-pages` in a second job that needs the first, because the
   deploy step can miss an artifact uploaded moments earlier in the same job.
   The deploy job needs `pages: write`, `id-token: write` and the `github-pages`
   environment. See the `publish-badges` and `deploy-badges` jobs in
   [the CI workflow](https://github.com/ignaciosp82/VeriTrellis/blob/main/.github/workflows/ci.yml).
3. Reference each JSON file through the Shields endpoint and link to the report.

```markdown
[![Verification status](https://img.shields.io/endpoint?url=https%3A%2F%2F<owner>.github.io%2F<repo>%2Fbadges%2Fverification.json&style=flat)](https://<owner>.github.io/<repo>/report.html)
```

Repeat the image for `requirements`, `criteria`, `direct-tests`, `regressions`,
`gate` and, when the project has those checks, `security` and `mutation`. A failed or skipped verification deploys nothing, so the previous
badges stay online. Shields.io caches endpoint responses for about five minutes
and GitHub caches README images, so a new result can take a few minutes to
appear. Shields.io must be able to read the JSON, so this only works when the
Pages site is public. For a private project, serve the SVG files instead.

## CI artifacts

GitHub Actions publishes the generated directory in the project's vt-self-verification artifact. The [downstream templates](../../examples/downstream-js/) generate `vt-badges/` with the release policy in every pipeline and keep it in their evidence artifacts. For GitLab CI, copy [the reusable template](../../examples/badges/gitlab-ci.yml) into the project and include it with `include:local`. Append `- !reference [.vt-badges, script]` to the verification job's script after recording evidence and before propagating its result. Extend `.vt-badges` for artifact collection or merge its paths into existing artifacts. Set VT_BASE and VT_POLICY for comparisons and gates. Use an installed vt build with badges support.

Run verification and badge generation in the same execution environment. A change to the executable or environment fingerprint can make previous results inapplicable. For custom test commands, set `evidence_type = "test"` in the verification profile to include them in the direct test metric.

## Exit codes

0 means the files were written. 1 indicates an invalid option, policy, revision or output failure. Use vt gate to enforce policy in CI.

## Common errors

Choose a fresh output directory for each run. Resolve worktree changes before generating badges. Inspect the JSON report for missing evidence.
