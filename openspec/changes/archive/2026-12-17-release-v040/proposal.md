## Why

Publish quality gates, verification badges, the interactive report, requirement retirement, the MCP server improvements and the importer fixes in the official binary distribution.

## What Changes

- Validate the official v0.4.0 candidate in the regression and recovery pull requests of the JavaScript pilot.
- Publish the stable release from the candidate commit after it passes, pin the GitHub Actions and GitLab CI templates to v0.4.0 and refresh the pilot receipts with jobs that ran those templates.
- Require the candidate and the stable release to be tagged from the same commit.

## Capabilities

### Modified Capabilities

- `binary-distribution`
