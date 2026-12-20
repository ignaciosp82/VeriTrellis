## Why

`vt badges` shows verification, requirements, criteria, direct tests,
regressions and the quality gate, but nothing about dependency security. Since
the native `osv-scanner` format (#45) the evidence keeps the normalized scan,
so a badge can say whether the locked dependencies of a revision meet the
project's severity policy ([#47](https://github.com/ignaciosp82/VeriTrellis/issues/47)).

## What Changes

- `vt badges` always writes a `security` badge: green `compliant`, red
  `N violations`, grey `incomplete` or `unavailable`.
- The JSON report summary gains `dependency_scans`, the per-lockfile counts the
  badge reads.
- The gate pilot and the CI site assembly expect the new badge file.

## Capabilities

### Modified Capabilities

- `verification-badges`: new requirement BDG-002 for the security indicator.

## Impact

`internal/project` (report summary), `cmd/vt` (badges), `scripts/gate_pilot.py`,
the CI site check, self-verification mappings, docs (badges, report,
dependency scanning, DESIGN 13.7). No database or bundle change.
