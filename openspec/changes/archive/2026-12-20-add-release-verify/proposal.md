## Why

Maintainers decide whether a release candidate is ready by combining several
views: `vt diff` for regressions, `vt status` for coverage, `vt gate` for the
policy, and the evidence of each job. Nothing ties these to the tags of the
previous release and the candidate, and nothing refuses approval when the
candidate lacks evidence ([#56](https://github.com/ignaciosp82/VeriTrellis/issues/56),
DESIGN 13.14).

## What Changes

- New command `vt release verify --base <revision> [--target <revision>]
  [--policy <file>] [--report-url <url>] [--format text|json]`.
- It resolves both names to commits, requires the target to be the clean
  checked-out commit, and reports scope, requirement and criterion counts,
  regressions, failures, missing evidence, the gate decision and links to the
  current evidence.
- Decision APPROVED (exit 0), REJECTED (1) or INCOMPLETE (2); command errors
  exit 3. Missing evidence always blocks approval.
- Nothing is published, tagged or signed.

## Capabilities

### New Capabilities

- `release-verification`: REL-001, consolidated release-candidate assessment.

## Impact

`internal/project` (assessment on top of the report and gate), `cmd/vt`
(command, exit codes, help), the bundled agent skill, self-verification
mappings and docs (CLI page and index, README, quality gates, DESIGN 13.14,
site EN and ES). No database, bundle or MCP change.
