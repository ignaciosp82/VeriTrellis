## Context

Local evidence is current when its plan hash matches the approved plan. That hash includes the absolute project root, filtered environment variables, the database path and criterion row IDs, so it never matches in another workspace. Manual review fingerprints are already free of local details.

## Goals / Non-Goals

Move evidence between clean workspaces of one project, prove where it came from and keep the current-state rules honest. Transferring credentials, approving commands, trusting a checksum alone, keyless signing and re-exporting imported evidence are out of scope.

## Decisions

- **Bundle.** A ZIP with exactly `manifest.json`, `manifest.sig` and `evidence.json`. The manifest (`veritrellis.evidence/v1`) names the project ID and name, the full commit, the generator, SHA-256 fingerprints of the configuration and mapping files, and the size and digest of `evidence.json`. No commands, paths, environment variables or logs are exported.
- **Provenance.** Ed25519 signs the manifest bytes. The private key comes from an environment variable (default `VT_EVIDENCE_SIGNING_KEY`). Trusted public keys are named entries under `evidence.trust.keys` in the committed configuration, so trust changes go through review. Unsigned bundles and unknown signers are rejected.
- **Identity.** `project.id` is written by `vt init` and must match on both sides. The bundle's commit must exist in the importing repository and every criterion must be imported by external ID.
- **Context.** New evidence stores two fingerprints of its plan without local details. The portable one covers the commit, requirement, criterion content, mapping sources and declared profile (command, result format, timeout, image). The strict one adds the platform and the executable hash or Docker image, bootstrap and flags. `evidence.trust.match` chooses which one imported automated evidence must match; `strict` is the default. Local evidence still requires the full plan hash. Older evidence is exported with fingerprints only when it is still current in the exporting workspace, and otherwise imports as historical.
- **Idempotence.** Schema version 7 adds a unique `evidence_uid` to automated and manual evidence, filled for existing rows during the upgrade. Import skips records already present and rejects a different record with the same ID.
- **Safety.** Import reads only regular entries with the three fixed names and at most 32 MiB each, verifies everything before writing, uses one transaction and never runs commands. `--dry-run` rolls back after counting.

## Risks / Trade-offs

Strict matching keeps evidence from another platform historical, which is correct but may surprise users; `portable` is an explicit opt-in. Whoever holds a trusted private key can sign evidence, so keys belong in CI secrets and can be rotated by editing the configuration. A forked configuration that keeps `project.id` and the trusted keys accepts the original project's bundles, which is intended for shared evidence.
