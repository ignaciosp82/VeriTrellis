# Dependency scanning in a real project

Record whether a revision's locked dependencies meet a severity policy, as vt
evidence. The [dependency scan pilot](../examples/dependency-scan/) shows the
pattern with a fixed advisory fixture. This guide applies it to a real project,
where advisories change every day.

## What you get

- `PASSED` when the scan completes and no finding reaches the threshold.
- `FAILED` when it completes with a finding at or above the threshold. The
  evidence lists package, installed version, advisory and severity of every
  finding.
- `ERROR` when the scanner cannot run, has no advisory database, or returns
  output that does not add up. The evidence says why. A broken scan never counts as a pass or as a
  confirmed violation.
- `TIMEOUT` when the profile's `timeout_seconds` expires.

The evidence is bound to the commit, so `vt diff`, `vt report` and `vt gate`
treat it like any other check.

## Show it as a badge

[`vt badges`](cli/badges.md) writes a `security` badge from the current scans.
The badge is green (`compliant`) when every mapped OSV lockfile and Go module has
a current, complete passing scan. A confirmed violation takes precedence and
turns the badge red. Missing or broken scans are grey (`incomplete`), as is
the absence of scan targets (`unavailable`). The JSON report counts
`lockfiles` and `modules` separately under `summary.dependency_scans`. Each
target contributes its worst current state once, even across several criteria.
The badge describes the published revision and its advisory snapshot.

## Configure the check

vt reads OSV-Scanner's JSON report itself with the `osv-scanner` result
format, so no wrapper script is needed. Map the lockfile to a criterion and
give it a profile:

```yaml
# test-mappings.yaml
requirements:
  - id: SEC-010
    criteria:
      - id: SEC-010-01
        tests: [package-lock.json]
```

```toml
# veritrellis.toml: add the mappings file to [paths] and these tables
[paths]
mappings = ["test-mappings.yaml"]

[security]
execution_mode = "local"
allow_network = true
minimum_severity = "high"

[profiles.dependencies]
selector = "package-lock.json"
command = ["osv-scanner", "scan", "source", "--all-packages", "--format", "json", "-L", "package-lock.json"]
result_format = "osv-scanner"
timeout_seconds = 300
```

The selector is the lockfile's path from the project root and must match the
`-L` argument. Add one profile and mapping per lockfile. `minimum_severity`
accepts `low` (the default: any finding fails), `moderate`, `high` and
`critical`, and applies to every `osv-scanner` profile. See
[OSV-Scanner reports](configuration.md#osv-scanner-reports) for every rule.

Install a pinned scanner on PATH, for example
`go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0`.
vt passes `PATH` and `HOME` to the profile but not other variables, so put
every scanner setting in the command. The
[Docker runner](architecture.md#docker-runner) has no network and receives
only committed files, so use local execution unless the image already holds
the scanner and its database.

Read the result with `vt verify` or `vt report`. A failure lists
each finding, highest severity first:

```text
Result: FAILED SEC-010 / SEC-010-01 [dependencies], evidence 12
  Scan: 412 packages, 1 finding, 1 at or above high
    lodash 4.17.20: GHSA-35jh-r3h4-6jhm (high)
```

The Go, Python and Rust databases publish advisories without a GitHub severity
label. Each one takes the label of its GitHub alias when the report lists both
for the package. Without one, the result is `ERROR` and names the advisory,
rather than a level guessed from CVSS. Accept or remove it as
described in [accept a known advisory](#accept-a-known-advisory).

## Choose where advisories come from

### Online: always current

Without `--offline`, OSV-Scanner queries [osv.dev](https://osv.dev) on every
run. OSV.dev aggregates GitHub, npm, PyPI, Go, RustSec and other advisory
sources, so there is nothing to update. The machine running vt needs HTTPS
access to `api.osv.dev`.

The same commit can pass today and fail tomorrow when an advisory is published.
That is the point in a real project. Re-run the check on a schedule as well as
on pushes, and read a new `FAILED` on an unchanged commit as a new advisory,
not a code regression.

### Offline: a database you refresh

Add `--offline` and `--local-db-path=.osv-cache` to the command to read a
local copy instead. Use it when CI has no network during verification, to scan
many lockfiles without many API calls, or to know exactly which database
produced a result. `--local-db-path` is the command-line form of
`OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY`; it is hidden in the scanner's help, so
check it when you upgrade the scanner.

```toml
command = ["osv-scanner", "scan", "source", "--offline", "--local-db-path=.osv-cache", "--all-packages", "--format", "json", "-L", "package-lock.json"]
```

Download the databases for the ecosystems in a lockfile:

```sh
OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY="$PWD/.osv-cache" \
  osv-scanner scan source --offline-vulnerabilities --download-offline-databases -L package-lock.json
```

This exits 0 or 1 like a scan. With 2.8.0 it writes
`.osv-cache/osv-scalibr/<ecosystem>/all.zip`; the npm file was about 225 MB in
December 2026. Add `.osv-cache` to `.gitignore`: vt requires a clean worktree,
and ignored files do not count.

In GitHub Actions, refresh it at most once a day and reuse it between runs:

```yaml
on:
  push:
  schedule:
    - cron: "0 6 * * *"  # catch advisories published since the last push

jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: stable
      - run: |
          go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0
          echo "$(go env GOPATH)/bin" >> "$GITHUB_PATH"
          echo "day=$(date -u +%F)" >> "$GITHUB_OUTPUT"
        id: setup
      - uses: actions/cache@v6
        id: osv
        with:
          path: .osv-cache
          key: osv-db-${{ steps.setup.outputs.day }}
          restore-keys: osv-db-
      - name: Refresh the OSV database
        if: steps.osv.outputs.cache-hit != 'true'
        run: |
          OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY="$PWD/.osv-cache" \
            osv-scanner scan source --offline-vulnerabilities --download-offline-databases \
            --format json -L package-lock.json > /dev/null || [ $? -eq 1 ]
      # Then build or install vt and run vt verify as usual.
```

If the refresh fails, the job stops before verification. If `.osv-cache` is
missing an ecosystem, the scan exits 127 and vt records `ERROR` with the
scanner's message, never a pass.

### Fixed fixture: reproducible tests

The [pilot](../examples/dependency-scan/) builds its database from one
committed OSV record, so CI always yields the same outcomes. Use that approach
to test the configuration itself, not to judge a real project. With today's data,
`lodash 4.17.21`, the pilot's compliant version, fails on a newer high
advisory, GHSA-r5fr-rjxr-66jc.

## Go modules with govulncheck

Use the exact module path declared by `go.mod` as the selector and map it to
a criterion. For example, with a pinned govulncheck on PATH:

```toml
[profiles.go-live]
selector = "example.org/myapp"
command = ["govulncheck", "-format", "json", "./..."]
result_format = "govulncheck"
timeout_seconds = 300
```

By default [govulncheck](https://go.dev/doc/security/vuln/) queries the public
Go vulnerability database. The approved command controls the package pattern
and advisory source. Use `./...` for the whole module. For an offline scan,
pass `-db file:///path/to/db` before the package pattern. Keep a versioned
snapshot and check the recorded date. vt cannot tell whether a snapshot is
the newest available.

- A zero exit permits evaluation. vt requires a source scan at symbol level,
  a scanner version, database identity and modification time, and an SBOM
  containing the selected module with roots inside it.
- A finding with a function in the first trace frame fails the policy.
  vt counts each advisory, module and symbol combination once and shows the
  caller and available fix. Module and package findings without a call are
  informational. OSV severity settings do not apply.
- A failed process or incoherent stream yields `ERROR`. A timeout yields
  `TIMEOUT`. Neither supplies confirmed findings.
- Reports and signed bundles retain `scan.go` with the module inventory,
  database metadata and `not_called` IDs. The inventory includes the root
  module and the standard library when listed in the SBOM.

[VeriTrellis's profile](../verification/verification.toml) invokes the pinned tool
from a separate Go module. Its [offline fixtures](../examples/go-vulncheck/)
exercise known outcomes independently of live advisories.

## Accept a known OSV-Scanner advisory

To accept a finding for a while, add an `osv-scanner.toml` next to the
lockfile. It applies to that directory only:

```toml
[[IgnoredVulns]]
id = "GHSA-35jh-r3h4-6jhm"
effectiveUntil = 2027-03-31
reason = "template() never receives untrusted input"
```

The scanner drops the advisory from its output until that date. Commit the file
so the exception is reviewed and tied to a revision.

## OSV-Scanner limits

- vt requires a GitHub severity label. Advisories without one, which can
  happen outside GitHub-reviewed ecosystems, end as `ERROR` until you accept
  them with an `osv-scanner.toml` exception or update the dependency.
- One profile scans one lockfile. A repository with several lockfiles needs a
  profile and a mapping for each; `-r .` gives a report vt rejects.
- Secret scanning, static analysis and container images need separate checks.

See the [CI security inventory](ci-security-checks.md) for scanner scope, fixture outcomes and failure handling.
