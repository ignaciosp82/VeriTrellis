## 1. Report

- [x] 1.1 Add `dependency_scans` to the report summary, counting lockfiles of `osv-scanner` checks once with their worst state.

## 2. Badge

- [x] 2.1 Write the `security` badge from the summary: compliant, violations, incomplete or unavailable.
- [x] 2.2 Expect the badge in the gate pilot and the CI site assembly.

## 3. Verify

- [x] 3.1 Unit-test the lockfile classification and the badge states.
- [x] 3.2 Check the badge and report end to end with recorded OSV-Scanner evidence.
- [x] 3.3 Map BDG-002 in self-verification.

## 4. Document

- [x] 4.1 Document the badge in docs/cli/badges.md, docs/cli/report.md, docs/dependency-scanning.md and DESIGN 13.7.
- [x] 4.2 Merge the delta into `openspec/specs/verification-badges` and archive the change.
