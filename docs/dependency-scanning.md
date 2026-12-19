# Dependency scanning in a real project

Record whether a revision's locked dependencies meet a severity policy, as vt
evidence. The [dependency scan pilot](../examples/dependency-scan/) shows the
pattern with a fixed advisory fixture. This guide applies it to a real project,
where advisories change every day.

## What you get

- `PASSED` when the scan completes and no finding reaches the threshold.
- `FAILED` when it completes with a finding at or above the threshold. The
  failure lists package, installed version, advisory and severity.
- `ERROR` when the scanner cannot run, has no advisory database, or returns
  output that does not add up. A broken scan never counts as a pass or as a
  confirmed violation.
- `TIMEOUT` when the profile's `timeout_seconds` expires.

The evidence is bound to the commit, so `vt diff`, `vt report` and `vt gate`
treat it like any other check.

## Why a pytest wrapper

vt records any nonzero exit of a plain command as `FAILED`. OSV-Scanner exits 1
for findings, but also 127 for errors and 128 when it finds no lockfile. Running
it directly would turn a broken scan into a policy violation. A pytest fixture
that raises on errors makes vt record `ERROR` instead, as in the pilot.

Save this as `dependency_policy.py` in the project root and adjust `LOCKFILE`
and `THRESHOLD`:

```python
"""Dependency policy check for vt: PASSED, FAILED or ERROR from OSV-Scanner."""
import json
import os
from pathlib import Path
import subprocess

import pytest

LOCKFILE = "package-lock.json"
THRESHOLD = "high"
LEVELS = ("low", "moderate", "high", "critical")
CACHE = Path(".osv-cache")  # Refreshed by CI. Without it, the scanner queries osv.dev.


@pytest.fixture
def violations():
    args = ["osv-scanner", "scan", "source", "--format", "json", "-L", LOCKFILE]
    env = dict(os.environ)
    if CACHE.is_dir():
        args.append("--offline")
        env["OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY"] = str(CACHE.resolve())
    result = subprocess.run(args, capture_output=True, text=True, env=env, timeout=600)
    if result.returncode not in (0, 1):
        raise RuntimeError(f"osv-scanner exited {result.returncode}: {(result.stderr.strip().splitlines() or ['no output'])[-1]}")
    found = []
    for source in json.loads(result.stdout)["results"]:
        for item in source["packages"]:
            package = item["package"]
            for vulnerability in item.get("vulnerabilities") or []:
                label = ((vulnerability.get("database_specific") or {}).get("severity") or "").lower()
                if label not in LEVELS:
                    raise ValueError(f"{vulnerability['id']} has no GHSA severity")
                found.append((package["name"], package["version"], vulnerability["id"], label))
    if (result.returncode == 1) != bool(found):
        raise ValueError("exit code disagrees with findings")
    return [f for f in found if LEVELS.index(f[3]) >= LEVELS.index(THRESHOLD)]


def test_dependency_policy(violations):
    assert not violations, violations
```

Map it to a criterion and give it a profile:

```yaml
# test-mappings.yaml
requirements:
  - id: SEC-010
    criteria:
      - id: SEC-010-01
        tests: ["dependency_policy.py::test_dependency_policy"]
```

```toml
# veritrellis.toml: add the mappings file to [paths] and these tables
[paths]
mappings = ["test-mappings.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.dependencies]
selector = "dependency_policy.py::test_dependency_policy"
command = ["python"]
result_format = "pytest"
timeout_seconds = 300
```

vt passes `PATH` and `HOME` to the profile but not other variables, so the
wrapper reads its settings from the file, not the environment. Install a pinned
scanner on PATH, for example
`go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0`.
The [Docker runner](architecture.md#docker-runner) has no network and receives
only committed files, so use local execution for this profile.

## Choose where advisories come from

### Online: always current

Without `.osv-cache`, OSV-Scanner queries [osv.dev](https://osv.dev) on every
run. OSV.dev aggregates GitHub, npm, PyPI, Go, RustSec and other advisory
sources, so there is nothing to update. The machine running vt needs HTTPS
access to `api.osv.dev`.

The same commit can pass today and fail tomorrow when an advisory is published.
That is the point in a real project. Re-run the check on a schedule as well as
on pushes, and read a new `FAILED` on an unchanged commit as a new advisory,
not a code regression.

### Offline: a database you refresh

With `.osv-cache` present, the wrapper adds `--offline` and reads the local
copy. Use it when CI has no network during verification, to scan many lockfiles
without many API calls, or to know exactly which database produced a result.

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
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - run: |
          go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0
          echo "$(go env GOPATH)/bin" >> "$GITHUB_PATH"
          echo "day=$(date -u +%F)" >> "$GITHUB_OUTPUT"
        id: setup
      - uses: actions/cache@v4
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
missing an ecosystem, the scan exits 127 and vt records `ERROR`, never a pass.

### Fixed fixture: reproducible tests

The [pilot](../examples/dependency-scan/) builds its database from one
committed OSV record, so CI always yields the same outcomes. Use that approach
to test the wrapper itself, not to judge a real project. With today's data,
`lodash 4.17.21`, the pilot's compliant version, fails on a newer high
advisory, GHSA-r5fr-rjxr-66jc.

## Go modules with govulncheck

For a Go module, [govulncheck](https://go.dev/doc/security/vuln/) also tells
whether your code calls the vulnerable function. VeriTrellis checks its own
module this way; [examples/go-vulncheck](../examples/go-vulncheck/) has a
wrapper that turns its JSON into `PASSED`, `FAILED` or `ERROR` the same way.
Two things differ from OSV-Scanner:

- govulncheck exits 0 in JSON mode, with or without findings. Decide from the
  `finding` messages: one whose first trace frame has a `function` is a called
  vulnerability.
- An empty or unreadable `-db file://` directory scans as clean. Check the
  `db_last_modified` value in the `config` message. Without `-db` it uses
  vuln.go.dev, always current.

The Go database has no severity labels, so the policy is every called
vulnerability.

## Accept a known advisory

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

## Limits

- The wrapper requires a GHSA severity label. Advisories without one, which
  can happen outside GitHub-reviewed ecosystems, end as `ERROR`. Decide whether
  to map them from CVSS or treat them as a violation, and change the wrapper.
- Only lockfiles are scanned. Add `-L` per lockfile, or use `-r .` and adapt
  the wrapper, for repositories with several.
- Secret scanning, static analysis and container images need separate checks.
