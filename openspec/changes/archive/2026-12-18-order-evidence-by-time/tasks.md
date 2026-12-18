## 1. Ordering
- [x] 1.1 Order automated and manual evidence by `recorded_at`, then ID
- [x] 1.2 Require millisecond timestamps in imported bundles

## 2. Bundle metadata
- [x] 2.1 Fingerprint the configuration and mappings committed at the exported revision

## 3. Validation and documentation
- [x] 3.1 Extend `TestEvidencePortability` with an older imported failure after a newer local pass, a working-tree edit during export and a bundle with a short timestamp
- [x] 3.2 Map EVD-008-06 and EVD-008-07 in specs/test-mappings.yaml
- [x] 3.3 Document the ordering in docs/cli/evidence-import.md
- [x] 3.4 Merge the delta into openspec/specs and archive the change
