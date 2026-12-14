## Why

Dependency scan findings and incomplete scans need different outcomes so that CI and reviewers can tell whether a dependency violates policy or verification could not complete.

## What Changes

- Add a dependency scanning pilot for a project with a committed lockfile.
- Define structured outcomes for compliance, policy violations, and incomplete execution.
- Map the policy check to a requirement and demonstrate the three outcomes using vt and CI reports.

## Capabilities

### Added Capabilities

- `dependency-security`
