## Why

Publish milestone v0.7.0 in the official binaries: native OSV-Scanner results with `security.minimum_severity` (#85), govulncheck on VeriTrellis's own Go module (#84), the security badge (#86) and `vt gate` plus badges in the downstream CI templates (#83), with the fixes from the pre-release review (#88).

## What Changes

- Validate the official v0.7.0 candidate in the regression and recovery pull requests of the JavaScript pilot, whose branches already run the gate template of #83.
- Publish the stable release from the candidate commit, pin the GitHub Actions and GitLab CI templates to v0.7.0 and refresh the pilot receipts with jobs that ran those templates.
- Record v0.7.0 as delivered in DESIGN.md and drop it from the next releases in ROADMAP.md.

## Capabilities

### Modified Capabilities

None. The release follows DST-003 as established by the v0.4.0 release. The template change itself is covered by the change `2026-12-19-gate-downstream-templates` in the same pull request.
