# History threat model

[Issue #158](https://github.com/ignaciosp82/VeriTrellis/issues/158) informs the [proposed history design](../DESIGN.md#security-and-privacy-boundaries). **Local, Team and Enterprise are design targets.** No preset, remote synchronization or independent rollback check is available today.

## Current guarantees

The [signed bundle importer](security.md) follows [EVD-008](../openspec/specs/evidence/spec.md#requirement-evd-008-move-evidence-between-workspaces). The committed configuration and local checkout must be trustworthy. A listed key holder can assert false results. A signed bundle alone cannot prove that the claimed tests ran or that later failures have been retained.

| OpenSpec scenario | Existing check |
| --- | --- |
| EVD-008-01, 05 | Round trip with signer attribution and require a project ID for export. |
| EVD-008-02, 06 | Reimport without duplicates and preserve observation order despite late arrival. |
| EVD-008-03 | Reject altered entries, traversal, unknown commits, other projects and untrusted keys without writes. |
| EVD-008-04, 07 | Check execution context and fingerprint committed configuration. |

## Boundaries for future work

1. **Workspace to runner.** PR code, mappings, subprocesses and agent input may be hostile. Keep privileged policy, signing keys and publication credentials outside this boundary. Approval of a command does not confer release authority.
2. **Runner to publisher.** A protected job authenticates the workflow, event, repository, revision, selection and complete results before signing. It must not execute incoming code. Bind the run, attempts, scope, configuration, mappings, context and object digests to that statement.
3. **Storage to reader.** Treat remote paths, indexes, manifests and objects as hostile even over an authenticated connection. Authorize reads, writes and deduplication per project. Separate storage administration from verification authority. Keep independent checkpoints outside the provider's control.
4. **Reader to decision.** Separate retained observations from evidence eligible for status or gates. Require authorized provenance, matching scope and revision, strict context unless explicitly portable, and any freshness guarantee the decision needs. Apply output permissions to CLI, MCP, reports and diagnostics.

## Negative test matrix

Each row gives the enforcement point, a counterexample with the expected outcome and the remaining risk. Run lower-level tests again under stronger policies where applicable. For shared policies, test direct provider access as well as vt. These are acceptance cases for future changes, separate from the current EVD-008 checks.

### Local

Trust the OS account and local SQLite files. Require no network or account service. Keep explicit signed bundle exchange.

| Threat | Enforcement | Negative test and expected result | Residual risk |
| --- | --- | --- | --- |
| Malicious writer | Check project ID and committed signer list before import. | Import a valid bundle for another project with a listed key. Reject without writes. | A process with database write access can bypass vt. |
| Untrusted PR | Keep import data inert and execution separately approved. | Supply a bundle containing a script entry. Reject it and verify no process ran. | A user can still approve malicious local code. |
| Replay | Compare immutable record identity and content inside the transaction. | Reimport the same attempt twice. Counts and order stay unchanged. Reject changed content under the same ID. | Distinct attempts can convey identical claims. |
| Rollback | Mark freshness unknown without an independent checkpoint. | Restore yesterday's database. Refuse a decision requiring latest history. | Local deletion may be undetectable. |
| Tampering | Verify signature, digests and complete references before commit. | Flip a result byte. Reject the entire bundle including valid rows. | A stolen trusted key can sign false data. |
| Data leak | Restrict local files and allowlist exported fields. | Seed environment and output with a canary. Check it is absent from the export and errors. | Users sharing the OS account can inspect local data. |
| Resource exhaustion | Bound input, expanded bytes, entries and paths before extraction. | Offer a compressed entry just above the expansion limit. Abort without staging outside the project. | Repeated attempts consume local resources. |

### Team

Add signed shared runs, scoped roles and separate audit events. Require authenticated transport and enforce access at the provider.

| Threat | Enforcement | Negative test and expected result | Residual risk |
| --- | --- | --- | --- |
| Malicious writer | Check publisher authority independently of storage rights. | Let a maintainer append a self-signed pass directly. Exclude it and record rejection. | An authorized publisher can lie. |
| Untrusted PR | Isolate credentials and constrain publishers to approved refs and jobs. | Submit a fork artifact claiming main. Deny signing and publication without exposing secrets. | A compromised approved runner can fabricate output. |
| Replay | Bind source revision, selection and attempt to the manifest. | Present a previous pass for a new revision. Keep it historical and deny current credit. | Valid retries can obscure failures in summaries. |
| Rollback | Compare against any independent anchor and expose missing guarantees. | Serve an older signed index to a fresh clone without an anchor. Report unknown freshness and block freshness-dependent gates. | Consumers accepting unknown freshness can see stale history. |
| Tampering | Verify every required object before activating the manifest. | Interrupt upload before the last pack. Preserve the previous view and report incomplete publication. | A writer can withhold objects indefinitely. |
| Data leak | Scope credentials, reads and object lookups to a project. | Request a known digest belonging only to another project. Deny without revealing existence or payload. | Authorized readers can redistribute results. |
| Resource exhaustion | Cap concurrent transfers, retry counts and aggregate decoded bytes. | Return transient errors forever. Stop at the retry limit without advancing the cursor. | Many independent readers can overload a share. |

### Enterprise

Require independent freshness, tested recovery and provider audit controls. Use managed identities where available. Fail closed when mandatory controls are unavailable.

| Threat | Enforcement | Negative test and expected result | Residual risk |
| --- | --- | --- | --- |
| Malicious writer | Check protected role policy, revocation and independent provider logs. | Replay a revoked publisher's signed run. Quarantine it, reassess affected gates and retain the audit trail. | Revocation cannot undo earlier release decisions. |
| Untrusted PR | Validate workload identity and workflow provenance in the protected job. | Supply an approved repository token from an unauthorized workflow. Deny signing and audit the decision. | Compromise of the identity issuer undermines checks. |
| Replay | Bind publications to project and protected checkpoint lineage. | Resubmit a previously accepted run as a new checkpoint without a valid successor. Refuse advancement. | Independent checkpoint compromise defeats this control. |
| Rollback | Require an independently verified head during reads and recovery. | Restore an older valid backup below the anchored head. Block official use until recovery reconciles both. | An unavailable anchor can delay releases. |
| Tampering | Reconcile restored objects, signed references and external audit records. | Remove an attempt and rebuild the index. Reject the inconsistent restore and alert operators. | Correlated loss can prevent recovery. |
| Data leak | Enforce least privilege and redact audit and diagnostic output. | Use an expired credential containing a canary. Deny access and check all logs for the canary. | Audit metadata can reveal activity patterns. |
| Resource exhaustion | Isolate project quotas and cap verification work per request. | Flood one project with oversized manifests. Reject over-budget work while a second project remains readable. | Shared infrastructure can still be saturated. |

## Failure handling and ownership

Stage incoming data until validation completes. On failure roll back partial writes, preserve the last accepted snapshot and distinguish stale or unavailable history from a successful empty result. Never silently weaken policy or turn missing evidence into a pass. A failed publication must remain visible separately from the original verification result.

Record project, actor, operation, target, time and decision for shared operations without secrets. If mandatory auditing fails, block the operation. After suspected compromise, suspend the affected authority, quarantine suspect evidence, verify the independent checkpoint where required, restore from a validated backup and recompute decisions before resuming.

Use #152 for capability negotiation, #159–#163 for authority, credentials, signing and revocation, #164–#165 for privacy and audit, and #166–#177 for provider-specific limits, recovery and conformance. Specify numerical limits and test both sides of each limit before enabling a provider.

## Shared history permissions

The internal provider contract uses independent grants per authenticated principal and project. A provider must resolve identity and current grants itself, check access before looking up records and serialize permission changes with the final commit. Never trust a client-supplied role, agent flag or approval. A revoked grant also blocks replay.

| Role | Permitted operation |
| --- | --- |
| Reader | Query authorized snapshots |
| Publisher | Append automated runs, including empty attempts |
| Reviewer | Submit manual decisions |
| Maintainer | Rebuild indexes, compact and back up storage |
| Admin | Manage access, destructive retention and recovery |

Combine roles explicitly. An invocation carrying both manual reviews and automated selections or facts requires Publisher and Reviewer. A review-only submission can include its run envelope. Maintenance and recovery require separate controls over backup access and restored state. No grant permits editing published evidence, signing, or starting official verification. Those authorities must remain independent of storage.

Agents need Reader to read. Every other operation requires both its role and explicit provider-side write approval for the agent. Unknown roles, missing grants, wrong projects and unknown actions fail closed. Shared operations require authenticated transport, snapshot reads and project isolation. Reads also require provider-enforced read authorization. Changes require provider-enforced write authorization and publishing additionally requires atomic commit. Reject missing guarantees before storage access. Return no facts on denial and leave no partial writes. Resolve policy or capability errors before retrying.

The in-memory conformance tests exercise this contract. Local SQLite relies on operating system permissions. There is no deployed remote provider, identity service, role configuration, remote CLI or MCP endpoint. The maintenance and administrative checks model authorization only. They do not implement these operations.

## Signed history envelope v1

The internal contract for #161 binds a CI producer's claim to one run attempt. Existing `veritrellis.evidence/v1` ZIP files keep their own format, signatures and import policy. This contract does not enable remote publication, change SQLite trust, or implement keyless signing and re-export (#58).

The envelope carries `manifest` and `signature` as standard padded base64 in JSON. Sign the ASCII bytes of `vt-history-envelope`, a single zero byte and the exact manifest bytes with Ed25519. The manifest uses compact UTF-8 JSON with Go `encoding/json.Marshal` string escaping, no final newline and the following fields in order.

| Fields in wire order | Required value |
| --- | --- |
| `schema` | `veritrellis.history/v1` |
| `project` | Stable project identity |
| `source_commit`, `snapshot_commit` | Full lowercase Git IDs of the source and tested snapshot, 40 or 64 hex digits each |
| `run`, `attempt`, `ci_origin`, `signer` | Run ID, positive uint32 attempt, protected CI workflow identity and project signer alias |
| `scope`, `configuration`, `mappings`, `context`, `results` | SHA-256 digests of the corresponding immutable objects, 64 lowercase hex digits each |
| `artifacts` | Sorted unique artifact digests in the same format, at most 250,000 entries. Use an empty array when absent. |

Project, run and CI origin must each contain 1–4,096 UTF-8 bytes without surrounding whitespace, NUL or line breaks. Signer aliases use 1–64 ASCII letters, digits, dots, underscores or hyphens.

Before activation, obtain the expected project, commits, workflow, run, attempt and signer from protected policy and trusted CI metadata. Verify object contents and completeness independently and reconstruct the expected manifest. Select the key by expected project and alias from protected policy. Reject unsupported versions, malformed claims, unexpected bytes, unknown keys or invalid signatures without activating any facts. Do not retry with the bundle verifier. The internal verifier compares bytes and verifies the signature. The integrating provider must supply those trusted inputs, enforce transport limits and check replay, revocation and freshness separately. A signature alone cannot attest that a workflow actually ran.

## Official history eligibility

The shared history contract reserves `local:` project IDs for workspace use. Check project authorization before consulting storage. A run is identified by its project and run ID. Definitions and artifacts use project-bound digests, and artifact lookup and deduplication also require the project as part of the storage key. Identical bytes in another project confer no access.

At each official decision the provider must supply a consistent, current snapshot of protected policy, the expected CI selection and independently verified objects. Never populate these inputs from the candidate's claims alone.

1. Require the exact project, an explicitly allowed signer and CI origin pair and a trusted public key for that project. A Reader, Publisher or Admin grant alone conveys no signing authority.
2. Require a current key lifecycle and an independent receipt for first publication. Missing state blocks eligibility. Revocation applies to the SHA-256 fingerprint of the raw Ed25519 public key across its aliases in this policy.
3. Check the signed v1 manifest against the expected run, attempt, commits, scope and object digests. Recompute the signed context definition ID from the project, approval, portable hash and strict hash. Reject any substitution.
4. Compare the selected context hash with the current plan. The default is strict. Portable matching can tolerate a different executable or platform. It never relaxes signer authorization or freshness. Missing or malformed selected hashes and unknown modes fail closed.

A denial excludes the evidence from the official decision. Do not retry with a weaker policy or substitute local results. Eligible evidence can still report failure. The provider must check completeness, outcomes and policy freshness separately. See [signing key rotation](#signing-key-rotation).

This is an internal eligibility check for signed shared history. No remote service or official CLI gate is enabled. Existing workspace gates and evidence ZIP imports retain their local semantics. Local evidence needs a nonempty matching plan approval. A local pass or a trusted ZIP alone cannot authorize an official decision.

## Signing key rotation

Each protected project grant binds a signer alias and CI origin to the SHA-256 fingerprint of one raw Ed25519 public key. To rotate, activate a fresh key under a new alias, grant it explicit authority, switch publishing jobs and retire the old key. Retain the old alias, verification key, historical grant and ordered events so earlier publications remain verifiable. Replacing a key under an existing alias cannot inherit the old grant.

| State | Official use |
| --- | --- |
| Active | Accept publication at or after activation through the trusted decision checkpoint, subject to all other checks. |
| Retired | Only publications strictly before retirement and within the active interval remain eligible. A later replay retains its original receipt. |
| Revoked | Quarantine all evidence under the fingerprint, across aliases and including previously eligible publications. Never reactivate the key. |

The trusted adapter must obtain an authenticated, current snapshot of project policy, lifecycle events and first-publication receipts independently of the signer. Index each receipt by SHA-256 of the 64 raw signature bytes followed by the exact manifest bytes. Use the first durable publication time. A claimed execution date, Git timestamp, local clock or later upload cannot establish it. Record activation once, then optional retirement and terminal revocation. Event times must increase strictly and cannot exceed the checkpoint.

Quarantine also applies when timing is missing, inconsistent, outside the permitted interval or bound to a different envelope. Exclude quarantined records from official decisions. Preserve original bytes, receipts and events for investigation. After compromise, stop publication, revoke the fingerprint, reassess affected releases and obtain fresh verification with an authorized key. Restore missing timing only from independent evidence.

The internal evaluator reads this state without changing it. The future provider must authenticate and persist receipts, maintain an append-only event log, enforce checkpoint freshness and record quarantine decisions. There is no live timestamp service or key management command. Existing evidence ZIPs and workspace gates retain their own policies.

## History disclosure

The internal sharing contract derives separate outputs from verified private evidence. A trusted adapter must obtain the project and revision from the verified snapshot, authorize access and resolve policy independently of the records. Never publish the original snapshot, signed envelope, ZIP or private reports as a public summary.

| Audience | Allowed content |
| --- | --- |
| Authorized private workspace | Full evidence, including manual attribution and scanner findings. Restrict access to ZIPs and reports. |
| Authorized shared readers | Project-scoped opaque record ID, manual flag and outcome. No raw selectors, times, paths, commands, environment, logs, author, free text, scan findings or mutation details. |
| Public | Only independently reviewed counts of passed, failed, skipped, timeout and error records for the exact project and revision. No identifiers or artifact references. |

Counts describe records, including repeated attempts, rather than distinct criteria. Review small groups for inference risks. A changed count, wrong revision, missing approval or invalid record blocks the entire public projection. The adapter must supply a protected approval. The projection itself cannot authenticate the reviewer.

Artifact references are private by default. A project policy must explicitly approve the normalized logical name, project-bound digest and exact byte size. Convert backslashes to slashes. Reject absolute paths, drive names, empty segments, dot segments, leading or trailing dots and names outside the ASCII letter, digit, underscore, hyphen and dot allowlist. Logical names must fit 4,096 bytes. Do not resolve them on disk. A successful reference includes only that name, digest and size. Review the name itself for sensitive content. Approval never transfers artifact bytes.

These outputs cannot establish scope completeness, reproduce a scan, identify affected dependencies, authenticate a manual reviewer or satisfy official gates. Use separately authorized private evidence for those checks. There is no remote transport or public publishing command in this change. Local ZIPs retain their original format.

## Audit decisions

The internal shared-provider contract records an authorization decision before releasing data or committing a change. Operations cover reads, automated and manual writes, publication, signature verification, imports, index rebuild, compaction, backup, access changes, retention and recovery. Each event carries UTC time, project, actor, operation, target, decision and reason. Project-scoped opaque digests replace raw identifiers. Protect these records because stable identifiers still permit correlation.

Allowed events record authorization only. A provider must pair these with durable transaction outcomes to establish successful publication. Rejections classify permission denial, invalid or untrusted signatures, quarantine or other rejection without copying backend messages. Missing identity, invalid metadata, unknown operations, missing audit sinks and sink failures block the action. Keep rejected decisions outside rolled-back result transactions. Retain the protected identity mapping and provider logs separately to investigate direct storage access.

Local SQLite has no shared audit sink. [History doctor](cli/history-doctor.md) reports this as unsupported. It does not write an audit log or certify a workspace.
