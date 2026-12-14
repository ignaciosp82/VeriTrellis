## Why

Pull request reviewers need to see verification changes without downloading and searching the full report.

## What Changes

- Summarize the evolution reported by `vt` in GitHub Actions and link the full report artifact.
- Verify the PR base and proposed merge revision in the same project context. Retain the report on failed verification.
- Demonstrate a regression and a recovery in separate JavaScript pilot pull requests.

## Capabilities

### Modified Capabilities

- `ci-self-verification`
