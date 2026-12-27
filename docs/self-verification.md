# Reading the self-verification report

The main CI job runs `python scripts/self_verify.py --compare-parent --pilots --report ...` after the dependency and gate pilots. It needs a checkout with at least two commits. For a GitHub pull request the first parent is the target of the proposed merge. For a push it is the predecessor of the pushed commit.

The [dependency pilot](../examples/dependency-scan/) needs OSV-Scanner 2.8.0, which the job downloads as the prebuilt release binary and checks against a pinned SHA-256. Locally, install it on PATH before running the pilot. The SEC-001 and SEC-003 checks inside self-verification use recorded scanner output and a stand-in scanner, so they do not need OSV-Scanner.

The `go-live` profile runs the pinned govulncheck directly against https://vuln.go.dev on every self-verification. It supplies the security badge. Put the Go version from `go.mod` on PATH before running locally. vt sets `GOTOOLCHAIN=local`. A database outage prevents a successful verification and leaves the previous Pages snapshot online.

Separately, self-verification scans VeriTrellis's own Go module with [govulncheck](../examples/go-vulncheck/) against a committed advisory fixture, plus fixture modules for a fixed, a called and an uncalled vulnerable dependency. govulncheck is pinned in `examples/go-vulncheck/tools/go.mod` and runs with `go tool`, so it needs no install step, only network access to the Go module proxy the first time.

The job builds vt from the proposed source, verifies the parent's plan, then imports and verifies the proposed specifications in the same disposable database. The reports use snapshot IDs because verification uses a selected set of project files and a dedicated configuration. See `self-verification-revisions.json` for their source commits. Checks introduced on the proposed revision can lack base evidence. A standalone single-snapshot run has no parent and cannot report evolution.

## Adding a check

A Go test in `cmd/vt` or `internal/` needs only an entry in [`verification/test-mappings.yaml`](../verification/test-mappings.yaml). The [reusable profiles](configuration.md#reusable-profiles) in [`verification/verification.toml`](../verification/verification.toml) find its package by prefix. Mapped tests of one package run in one process, and each criterion gets the result of its own test. Name a test under `checks` only when it needs its own timeout. It then runs apart from the group. Scripts and other tools keep standalone profiles.

The timeout of a group covers all its tests. Raise it when a package gets close to the limit. To investigate one test, preview it with `vt verify --requirement <id> --criterion <id> --dry-run`, or use `--isolated` with `--all`.

A parent from before this layout ran each Go test with a different command, and evidence belongs to a command. For such a parent, `self_verify.py` uses the proposed profiles with the parent's own code, requirements and mappings, so the comparison keeps its base results. Later parents use their own profiles.

## External pilot evidence

Four mapped checks validate [recorded pilot results](../verification/pilot-receipts.json) offline. These checks cover named published versions. They do not execute the branch binary on a remote provider or predict whether the next release will pass. The HTML pilot cards identify the version and date. The template fingerprint records the local inputs reviewed at capture time. It does not prove that earlier releases shipped that template.

- DST-002-01 covers the v0.11.1 three-platform matrix and the expected Linux failure.
- DST-003-01 and CI-005-01 cover the v0.11.1-rc.1 and v0.11.1 regression and recovery PRs respectively.
- CI-006-01 covers v0.11.1 on a disposable GitLab CE instance with GitLab Runner. Its job IDs are local to that instance.

The [candidate assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51976990664) and [stable assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51980961509) each used the corresponding official Linux amd64 executable to compare v0.11.0 with [e3f08ab](https://github.com/ignaciosp82/VeriTrellis/commit/e3f08ab8788b6d40d9145f476ff0d97f2f997adc). Both tags for the patch point to that commit. The [downstream pilot runs](../examples/downstream-js/README.md#pilot-validation) verify the published packages separately.

### Refreshing receipts

Repeat the real jobs before updating the fingerprint. Download their original artifact ZIPs and verify their SHA-256 digests. Keep raw logs, credentials and archives outside Git. Use a private staging directory with the following layout.

- GitHub Actions uses `<run-id>/<runner>.log`, the ZIP and JSON metadata with the same stem, and extracted files under `<run-id>/<runner>/`. Metadata fields are job, result, artifact, digest, event, attempt, sha and time. Use the same attempt for all inputs.
- GitLab uses `gl<job-id>/` with metadata.json, artifact.zip, extracted vt-artifacts/ and summary.log containing the package check and summary rows from the trace. Metadata fields are job, result, event, sha, time and digest.

Each job's extracted artifact must contain `vt-gate.json` and `vt-badges/gate.json`. Receipts record the gate decision and the gate badge and require them to agree with the job result. Run `python scripts/pilot_receipts.py capture <directory>` and review the diff before committing. Capture checks the original artifacts and linked evidence. Subsequent CI runs validate the retained fields and input fingerprint. These records are reviewable fixtures, not signed attestations. A change to a reviewed input requires a new review. Update the version matrix in the validator when changing reference releases.

## OpenSpec importer compatibility

CI validates a small specification with the upstream CLI, reads its JSON and imports the same file with vt. Both tools must find the expected two requirements and three scenarios under the right parents. A fenced Markdown example must contribute no IDs. This is a separate CI check so ordinary Go tests do not install or invoke OpenSpec.

To reproduce the check on Linux with Node 24, Python 3, Git and Go, run from the repository root:

```sh
work=$(mktemp -d)
export OPENSPEC_VERSION=2.4.2 OPENSPEC_TELEMETRY=0
npm install --prefix "$work" --ignore-scripts --no-audit --no-fund "@fission-ai/openspec@$OPENSPEC_VERSION"
go build -o "$work/vt" ./cmd/vt
python3 scripts/check_openspec.py "$work/vt" "$work/node_modules/.bin/openspec" "$OPENSPEC_VERSION"
```

To upgrade, rerun with the candidate exact version and review the reported version and both ID lists. Update `OPENSPEC_VERSION` in [CI](../.github/workflows/ci.yml) and this example together. If IDs differ, keep the current pin and file a reproducer with the fixture, CLI version and output. Track any importer behavior change separately through OpenSpec.
