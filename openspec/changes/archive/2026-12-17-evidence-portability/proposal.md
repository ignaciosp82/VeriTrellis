## Why

Evidence lives in one local SQLite database. A CI job cannot reuse the results of another job, and a developer cannot inspect CI results with vt without rerunning every check (ROADMAP 13.12).

## What Changes

Add `vt evidence export`, `vt evidence import` and `vt evidence keygen`. Export writes a ZIP bundle with a versioned manifest, an Ed25519 signature and the evidence of one commit. Import validates provenance under the committed trust policy and records the evidence in one transaction. Add `project.id`, `evidence.trust.keys` and `evidence.trust.match` to `veritrellis.toml`, and database schema version 7 with stable evidence identifiers, context fingerprints and import provenance.

## Capabilities

### Modified Capabilities

- evidence: export, import and evaluate portable evidence.

## Impact

CLI, configuration, storage schema, status, diff, report, history, documentation, examples and self-verification.
