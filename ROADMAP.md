# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

### [v0.12.0](https://github.com/ignaciosp82/VeriTrellis/milestone/8) — Local SQLite history

Keep history offline and preserve every attempt. See the [storage design](DESIGN.md#1318-persistent-verification-history) and [package and transaction review](openspec/changes/archive/2026-12-26-plan-history-delivery/design.md).

1. Start with #209 and #158. Protect grouped attribution (#206) before #148, check importer compatibility (#220) before #149 and record a baseline (#213) before storage changes. Run coverage, race and dependency checks (#202, #207, #208) in parallel.
2. Define identities and versioned facts (#146–#151) before the provider contract (#152). Document ownership (#211) while implementing SQLite (#153). Prove rollback (#205) before merging the migration (#154).
3. Measure compression and batching (#155–#157). Release after checking project isolation, data minimization, legacy provenance, retry counts, matching and query parity, recovery and documentation (#212).

| Issue | Planned work | Priority |
| --- | --- | --- |
| [#146](https://github.com/ignaciosp82/VeriTrellis/issues/146) | Define the historical storage domain model | High |
| [#147](https://github.com/ignaciosp82/VeriTrellis/issues/147) | Assign stable identities to verification runs and retries | High |
| [#148](https://github.com/ignaciosp82/VeriTrellis/issues/148) | Separate process executions, case results and criterion evidence | High |
| [#149](https://github.com/ignaciosp82/VeriTrellis/issues/149) | Version requirements, criteria and historical scope | High |
| [#150](https://github.com/ignaciosp82/VeriTrellis/issues/150) | Version profiles, mappings and execution contexts | High |
| [#151](https://github.com/ignaciosp82/VeriTrellis/issues/151) | Deduplicate immutable history objects by project and content | High |
| [#152](https://github.com/ignaciosp82/VeriTrellis/issues/152) | Define the history provider interface and capability contract | High |
| [#153](https://github.com/ignaciosp82/VeriTrellis/issues/153) | Implement the normalized SQLite history provider | High |
| [#154](https://github.com/ignaciosp82/VeriTrellis/issues/154) | Migrate existing SQLite evidence without losing provenance | High |
| [#155](https://github.com/ignaciosp82/VeriTrellis/issues/155) | Compress history blocks and batch writes without losing attempts | Medium |
| [#156](https://github.com/ignaciosp82/VeriTrellis/issues/156) | Report history storage statistics and diagnostics | Medium |
| [#157](https://github.com/ignaciosp82/VeriTrellis/issues/157) | Benchmark historical storage and verify functional parity | High |
| [#245](https://github.com/ignaciosp82/VeriTrellis/issues/245) | Check compact evidence attribution and release assets | High |
| [#242](https://github.com/ignaciosp82/VeriTrellis/issues/242) | Review SQLite write and disk overhead before release | High |
| [#158](https://github.com/ignaciosp82/VeriTrellis/issues/158) | Define the distributed history threat model and security guarantees | High |
| [#202](https://github.com/ignaciosp82/VeriTrellis/issues/202) | Report cross-package coverage and detect regressions in CI | Medium |
| [#205](https://github.com/ignaciosp82/VeriTrellis/issues/205) | Test SQLite migration rollback and evidence integrity | High |
| [#206](https://github.com/ignaciosp82/VeriTrellis/issues/206) | Test execution safety and evidence attribution across grouped runs | High |
| [#207](https://github.com/ignaciosp82/VeriTrellis/issues/207) | Run Go race detection in a dedicated CI job | High |
| [#208](https://github.com/ignaciosp82/VeriTrellis/issues/208) | Review static analysis and dependency checks in CI | Medium |
| [#209](https://github.com/ignaciosp82/VeriTrellis/issues/209) | Map internal package dependencies and define history boundaries | High |
| [#211](https://github.com/ignaciosp82/VeriTrellis/issues/211) | Document architecture decisions and persistence ownership | Medium |
| [#212](https://github.com/ignaciosp82/VeriTrellis/issues/212) | Audit CLI examples, documentation and OpenSpec consistency | Medium |
| [#213](https://github.com/ignaciosp82/VeriTrellis/issues/213) | Establish reproducible runtime and resource baselines | Medium |
| [#220](https://github.com/ignaciosp82/VeriTrellis/issues/220) | Check importer compatibility with OpenSpec CLI 2.4.2 | Medium |

### [v0.13.0](https://github.com/ignaciosp82/VeriTrellis/milestone/11) — Trust and privacy

Apply the threat model from #158 to local fixtures before enabling any remote provider. Define roles and credentials before signing. Test isolation, revocation, redaction, audit records and MCP permissions together. Review extraction under #210 only where #148 and #152 show a concrete need. Publish performance comparisons against #157.

| Issue | Planned work | Priority |
| --- | --- | --- |
| [#159](https://github.com/ignaciosp82/VeriTrellis/issues/159) | Model history roles and enforce provider security capabilities | High |
| [#160](https://github.com/ignaciosp82/VeriTrellis/issues/160) | Resolve history credentials securely and redact secrets | High |
| [#161](https://github.com/ignaciosp82/VeriTrellis/issues/161) | Bind signed history manifests to run identity and provenance | High |
| [#162](https://github.com/ignaciosp82/VeriTrellis/issues/162) | Enforce project isolation and evidence trust policies | High |
| [#163](https://github.com/ignaciosp82/VeriTrellis/issues/163) | Define signing key rotation, retirement and revocation | High |
| [#164](https://github.com/ignaciosp82/VeriTrellis/issues/164) | Minimize sensitive information in shared verification history | High |
| [#165](https://github.com/ignaciosp82/VeriTrellis/issues/165) | Add security diagnostics and audit events for history operations | High |
| [#204](https://github.com/ignaciosp82/VeriTrellis/issues/204) | Strengthen MCP permission and request approval tests | High |
| [#210](https://github.com/ignaciosp82/VeriTrellis/issues/210) | Separate execution and evidence responsibilities where justified | Medium |
| [#214](https://github.com/ignaciosp82/VeriTrellis/issues/214) | Publish benchmark comparisons and flag performance regressions | Medium |

Release when unauthorized, tampered or revoked evidence cannot become trusted, legacy records remain identifiable and diagnostics disclose no secrets.

### [v0.14.0](https://github.com/ignaciosp82/VeriTrellis/milestone/9) — Shared history through filesystems and Git

Exchange signed runs incrementally between clean workspaces. Support directories, capable network shares, an isolated Git branch and a dedicated private repository. Apply authentication, authorization, integrity and recovery tests to each provider. See [shared history](DESIGN.md#shared-history-and-synchronization).

| Issue | Planned work | Priority |
| --- | --- | --- |
| [#166](https://github.com/ignaciosp82/VeriTrellis/issues/166) | Specify the portable history repository format | High |
| [#167](https://github.com/ignaciosp82/VeriTrellis/issues/167) | Publish immutable history objects and signed manifests | High |
| [#168](https://github.com/ignaciosp82/VeriTrellis/issues/168) | Implement a filesystem history provider with permission checks | High |
| [#169](https://github.com/ignaciosp82/VeriTrellis/issues/169) | Support network shares and detect unsafe filesystem capabilities | Medium |
| [#170](https://github.com/ignaciosp82/VeriTrellis/issues/170) | Publish history to an isolated Git branch securely | High |
| [#171](https://github.com/ignaciosp82/VeriTrellis/issues/171) | Support private dedicated Git history repositories | High |
| [#172](https://github.com/ignaciosp82/VeriTrellis/issues/172) | Build incremental and independently verifiable history indexes | High |
| [#173](https://github.com/ignaciosp82/VeriTrellis/issues/173) | Implement idempotent history push and pull | High |
| [#174](https://github.com/ignaciosp82/VeriTrellis/issues/174) | Handle concurrent history publishers and conflicting retries | High |
| [#175](https://github.com/ignaciosp82/VeriTrellis/issues/175) | Verify history integrity and detect rollback using independent checkpoints | High |
| [#176](https://github.com/ignaciosp82/VeriTrellis/issues/176) | Retrieve selected historical runs without losing scope or trust | Medium |
| [#177](https://github.com/ignaciosp82/VeriTrellis/issues/177) | Validate shared history providers across operating systems | High |

Release after a second clone can recover exactly the selected history, concurrent writers preserve every run and unauthorized or interrupted writes cannot corrupt the trusted view. Report missing rollback protection explicitly.

## Longer-term history plan

The following versions are tentative planning targets. They have no assigned milestones yet. See [delivery and validation](DESIGN.md#history-delivery-and-validation) for dependencies, security controls and exit criteria.

| Target | Scope | Validation |
| --- | --- | --- |
| v0.15.0 | Persistent GitHub Actions and GitLab CI history | Reproduce regression and recovery in the JavaScript pilot and verify protected publication in VeriTrellis. |
| v0.16.0 | Local and remote PostgreSQL, MySQL, MariaDB and SQL Server | Test concurrent transactions, project isolation, read-only roles and query parity. |
| v0.17.0 | S3 and compatible services, Azure Blob and Google Cloud Storage | Validate temporary identities, conditional writes, retries, transfer volume and cost. |
| v0.18.0 | Retention, backups, migration and recovery | Restore and migrate without loss, verify protected releases and rehearse key rotation. |
| v0.19.0 | Historical analytics, interactive reports, gates and MCP queries | Reconcile metrics with raw attempts and enforce privacy and query permissions. |
| v0.20.0 | External provider protocol and additional adapters | Publish conformance tests and evaluate HTTP, SFTP, WebDAV and OCI storage. |

An implementation requires its own tracked issue and OpenSpec change. The sequence can change as provider demand, security guarantees and benchmark results become clearer.

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Define a goal for each release and group issues by relevance and priority. There is no fixed issue limit.
- Defer secondary improvements if they would delay a release. Urgent fixes can ship in a patch release.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
