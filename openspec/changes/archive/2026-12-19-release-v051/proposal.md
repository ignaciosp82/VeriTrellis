## Why

Publish the fix for issue #73 in the official binaries: a dependency graph that is invalid only at the base revision blocked `vt diff` and `vt verify --changed`, so the commit that repaired the graph could not be compared with its parent (PR #74).

## What Changes

- Validate the official v0.5.1 candidate in the regression and recovery pull requests of the JavaScript pilot.
- Publish the stable patch release from the candidate commit, pin the GitHub Actions and GitLab CI templates to v0.5.1 and refresh the pilot receipts with jobs that ran those templates.
- Record v0.5.0 and v0.5.1 as delivered in DESIGN.md and drop v0.5.0 from the next releases in ROADMAP.md.

## Capabilities

### Modified Capabilities

None. The release follows DST-003 as established by the v0.4.0 release.
