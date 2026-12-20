## 1. Assessment

- [x] 1.1 Build the release assessment from the report: scope, counts, regressions, failures, missing evidence and current evidence links.
- [x] 1.2 Apply the release policy with strict defaults and decide APPROVED, REJECTED or INCOMPLETE.

## 2. Command

- [x] 2.1 Add `vt release verify` with `--base`, `--target`, `--policy`, `--report-url` and `--format`, resolving names to commits and requiring the target checkout.
- [x] 2.2 Map decisions to exit codes 0, 1, 2 and command errors to 3.

## 3. Verify

- [x] 3.1 Unit-test the policy defaults and decision precedence.
- [x] 3.2 Test previous, incomplete, passing and regressing candidates end to end with tags, a waiver and report links.
- [x] 3.3 Map REL-001 in self-verification.

## 4. Document

- [x] 4.1 Document the command in docs/cli, the README, quality gates, the agent skill, DESIGN 13.14 and the site (EN and ES).
- [x] 4.2 Add `openspec/specs/release-verification` and archive the change.
