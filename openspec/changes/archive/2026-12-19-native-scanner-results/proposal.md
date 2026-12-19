## Why

Dependency scanning only works through the pilot's Python scripts: a pytest
wrapper runs OSV-Scanner, validates its output and applies a severity
threshold, because vt would record any nonzero exit of a plain command as
`FAILED`. Every project has to copy that wrapper, and the findings live in a
side file instead of the evidence ([#45](https://github.com/ignaciosp82/VeriTrellis/issues/45)).

## What Changes

- New result format `osv-scanner`. vt reads the scanner's exit code and JSON
  report itself, validates that they add up, and applies a threshold.
- New setting `security.minimum_severity` (`low`, `moderate`, `high` or
  `critical`, default `low`). A finding at or above it gives `FAILED`.
- The normalized scan (packages, every finding with package, installed
  version, advisory and severity, the threshold, or the reason the scan could
  not be judged) is stored with the evidence. Database schema version 9 adds
  the `scan_json` column.
- `vt verify`, JSON, Markdown and HTML reports and the interactive dashboard
  show the scan; evidence bundles carry it and import validates it.
- The dependency scan pilot runs OSV-Scanner directly with the new format;
  `policy.py`, `scan.py` and `check_policy.py` are removed.

## Capabilities

### Modified Capabilities

- `dependency-security`: the evidence keeps the findings and the reason for an
  incomplete scan; new requirement SEC-002 for the native format.

## Impact

`internal/project` (new parser, verification, schema 9, evidence reading,
reports, bundles), `cmd/vt` (verify output, Markdown and HTML reports,
dashboard), the dependency scan example and its CI harness, self-verification
mappings, docs (configuration, dependency scanning, data model, architecture,
DESIGN 13.2, README, site). The security badge (#47) can read the stored scan.
