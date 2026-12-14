## Why

JavaScript projects using GitLab CI need the same revision-bound verification and review reports as projects using GitHub Actions.

## What Changes

- Add a reusable GitLab pipeline for push and merge request verification.
- Reuse the approved verification, evidence gate and evolution summary in the shared helper.

## Capabilities

### Modified Capabilities

- `ci-self-verification`
