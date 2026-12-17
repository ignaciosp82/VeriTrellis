# Dependency policy pilot with OSV-Scanner

Run from the repository root with Git, Go and Python with pytest on PATH.
Install the pinned scanner, then use a disposable output directory outside the
checkout.

```sh
go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.8.0
go build -o /tmp/vt ./cmd/vt
python examples/dependency-scan/pilot.py /tmp/vt /tmp/dependency-scan
```

The harness commits a temporary copy with the SEC-001 specification, previews
and approves its four test profiles, and checks the evidence in vt.json.
CI retains that report and the four decision files in vt-self-verification.

| Scenario | Input | Evidence |
| --- | --- | --- |
| SEC-001-01 | `lodash 4.17.21`, the fixed release | PASSED |
| SEC-001-02 | `lodash 4.17.20`, affected by GHSA-35jh-r3h4-6jhm (high) | FAILED |
| SEC-001-03 | Scanner run without its advisory database | ERROR |
| SEC-001-03 | Scan delayed past the 3-second profile timeout | TIMEOUT |

## How it works

scan.py runs [OSV-Scanner](https://github.com/google/osv-scanner) 2.8.0 with
`scan source --offline --all-packages --format json` on one committed npm
lockfile. It refuses any other scanner version. The offline database is built
for each run from the OSV records in `advisories/<ecosystem>/`. The fixture is
the published [GHSA-35jh-r3h4-6jhm](https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm)
record, unchanged, so results do not drift when the public database changes.

Before policy is applied, scan.py checks that:

- the scanner exited 0 (no findings) or 1 (findings), and anything else is an error;
- the JSON lists exactly the requested lockfile and at least one package;
- each finding has an advisory identifier and a GHSA severity label
  (`LOW`, `MODERATE`, `HIGH` or `CRITICAL`); severity is not derived from CVSS;
- the exit code agrees with the findings.

policy.py fails the test for high and critical findings. Any validation or
launch error fails pytest setup, which vt records as ERROR. Each case writes its
decision file before scanning, so a timed-out attempt still leaves a diagnostic.
The timeout case only delays the scan; it is the one simulated part of the pilot.

check_policy.py tests normalization and the threshold on recorded scanner
output in `fixtures/`, so project self-verification does not need the scanner.

## Updating the scanner or advisories

1. Change `SCANNER_VERSION` in scan.py and the `go install` version in
   `.github/workflows/ci.yml` and this README together.
2. Check where the new version reads its offline database and adjust
   `build_database` if the layout changed.
3. Rerun the scanner on both lockfiles, replace the recorded output in
   `fixtures/` (with paths under `/project`), and run check_policy.py and
   pilot.py.

To add an advisory, copy the published OSV record unchanged into
`advisories/<ecosystem>/<id>.json`; the record's `modified` field versions it.

## Scanning a real project

Drop `--offline` and the local database to query OSV.dev, or prepare a cache
with `--download-offline-databases` and keep `--offline` in CI. Results then
change as advisories are published, so record the scan date with the evidence.
Transitive dependencies are scanned as listed in the lockfile. Other ecosystems,
a native vt scanner format and secret scanning are outside this pilot.
