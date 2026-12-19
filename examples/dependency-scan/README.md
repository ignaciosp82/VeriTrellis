# Dependency policy pilot with OSV-Scanner

Run from the repository root with Git, Go and Python on PATH. Install the
pinned scanner, then use a disposable output directory outside the checkout.

```sh
go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0
go build -o /tmp/vt ./cmd/vt
python examples/dependency-scan/pilot.py /tmp/vt /tmp/dependency-scan
```

The harness commits a temporary copy with the SEC-001 and SEC-003
specification, builds the offline advisory database, previews and approves the
four profiles, and checks the evidence in vt.json. CI retains that report in
vt-self-verification.

| Scenario | Profile and lockfile | Evidence |
| --- | --- | --- |
| SEC-001-01 | `compliant`: `lodash 4.17.21`, the fixed release | PASSED |
| SEC-001-02 | `violation`: `lodash 4.17.20`, affected by GHSA-35jh-r3h4-6jhm (high) | FAILED, with the finding |
| SEC-001-03 | `incomplete`: the scanner points at an empty database directory | ERROR, with the scanner's diagnostic |
| SEC-001-03 | `timeout`: the scan starts after the 3-second profile timeout | TIMEOUT |

## How it works

Each profile runs [OSV-Scanner](https://github.com/google/osv-scanner) 2.8.0
directly with `scan source --offline --all-packages --format json` on one
committed lockfile, and declares `result_format = "osv-scanner"`. vt reads the
exit code and the JSON report itself. There is no policy script: see
[OSV-Scanner reports](../../docs/configuration.md#osv-scanner-reports) for the
checks vt applies before the threshold.

`minimum_severity = "high"` under `[security]` fails high and critical
findings. The selector of each profile is the lockfile it scans, so each case
has its own copy of the lockfile.

The offline database is built for each run from the OSV records in
`advisories/<ecosystem>/` into the ignored `osv-db/` directory, and the
profiles pass it with `--local-db-path`, the command-line form of
`OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY`. vt does not pass other environment
variables to profiles. The fixture is the published
[GHSA-35jh-r3h4-6jhm](https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm)
record, unchanged, so results do not drift when the public database changes.

The timeout case only delays the scan with `delay.py`; it is the one
simulated part of the pilot.

`fixtures/` holds the scanner's recorded output for both lockfiles. The Go
tests of the `osv-scanner` format read it, so project self-verification does
not need the scanner.

## Updating the scanner or advisories

1. Change `SCANNER_VERSION` in pilot.py, the `go install` version in this
   README, and `OSV_SCANNER_VERSION` with its `OSV_SCANNER_SHA256` (from the
   release's `osv-scanner_SHA256SUMS`) in `.github/workflows/ci.yml` together.
2. Check where the new version reads its offline database, that it still
   accepts `--local-db-path`, and adjust `build_database` if the layout changed.
3. Rerun the scanner on the compliant and violation lockfiles, replace the
   recorded output in `fixtures/` (with paths under `/project`), and run
   `go test ./internal/project ./cmd/vt` and pilot.py.

To add an advisory, copy the published OSV record unchanged into
`advisories/<ecosystem>/<id>.json`; the record's `modified` field versions it.

## Scanning a real project

See [dependency scanning](../../docs/dependency-scanning.md) for online and
refreshed offline advisories, CI scheduling and accepted exceptions.
