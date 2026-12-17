## 1. Storage and configuration
- [x] 1.1 Add schema version 7 with stable evidence IDs, context fingerprints and import provenance
- [x] 1.2 Add project.id, evidence.trust.keys and evidence.trust.match with validation

## 2. Export and import
- [x] 2.1 Record portable and strict context fingerprints for new evidence
- [x] 2.2 Export a signed bundle for one commit
- [x] 2.3 Validate signer, identity, commit, digests and entries, then import in one transaction
- [x] 2.4 Evaluate imported evidence in status, diff, report and history under the match policy
- [x] 2.5 Add vt evidence keygen

## 3. Validation and documentation
- [x] 3.1 Round-trip, reimport, rejection and context tests
- [x] 3.2 Document CLI pages, configuration, data model, security, README, example and site
- [x] 3.3 Map scenarios and update ROADMAP 13.12
