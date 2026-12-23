# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

### [v0.11.0](https://github.com/ignaciosp82/VeriTrellis/milestone/7) — Reusable verification profiles and grouped execution

Reduce repeated configuration and process launches while keeping each check independently auditable. See the [proposed design](DESIGN.md#1317-reusable-verification-profiles-and-grouped-execution).

| Issue | Planned work | Priority |
| --- | --- | --- |
| [#134](https://github.com/ignaciosp82/VeriTrellis/issues/134) | Coordinate the self-verification directory rename | Existing work |
| [#135](https://github.com/ignaciosp82/VeriTrellis/issues/135) | Define reusable profiles and compatibility defaults | High |
| [#136](https://github.com/ignaciosp82/VeriTrellis/issues/136) | Resolve selectors and handle ambiguous matches | High |
| [#137](https://github.com/ignaciosp82/VeriTrellis/issues/137) | Group approved Go tests by package | High |
| [#138](https://github.com/ignaciosp82/VeriTrellis/issues/138) | Attribute Go results to individual checks | High |
| [#139](https://github.com/ignaciosp82/VeriTrellis/issues/139) | Group pytest and JUnit XML checks safely | High |
| [#140](https://github.com/ignaciosp82/VeriTrellis/issues/140) | Discover candidate profiles | Medium |
| [#141](https://github.com/ignaciosp82/VeriTrellis/issues/141) | Preview and migrate existing configurations | Medium |
| [#142](https://github.com/ignaciosp82/VeriTrellis/issues/142) | Update MCP requests and agent skills | Medium |
| [#143](https://github.com/ignaciosp82/VeriTrellis/issues/143) | Migrate VeriTrellis self-verification | High |
| [#144](https://github.com/ignaciosp82/VeriTrellis/issues/144) | Benchmark performance and verify compatibility | High |

Start with profile resolution and per-case attribution. Enable grouped execution only after validating mixed outcomes and approval boundaries. Use the repository migration and benchmarks to assess release readiness.

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

### [v0.12.0](https://github.com/ignaciosp82/VeriTrellis/milestone/8) — Local history and security foundations

Preserve each attempt while sharing immutable definitions and artifacts within a project. Keep SQLite offline by default. Start with run identity, trust boundaries and the provider contract before migrating existing databases. See [the proposed storage and security design](DESIGN.md#1318-persistent-verification-history).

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
| [#158](https://github.com/ignaciosp82/VeriTrellis/issues/158) | Define the distributed history threat model and security guarantees | High |
| [#159](https://github.com/ignaciosp82/VeriTrellis/issues/159) | Model history roles and enforce provider security capabilities | High |
| [#160](https://github.com/ignaciosp82/VeriTrellis/issues/160) | Resolve history credentials securely and redact secrets | High |
| [#161](https://github.com/ignaciosp82/VeriTrellis/issues/161) | Bind signed history manifests to run identity and provenance | High |
| [#162](https://github.com/ignaciosp82/VeriTrellis/issues/162) | Enforce project isolation and evidence trust policies | High |
| [#163](https://github.com/ignaciosp82/VeriTrellis/issues/163) | Define signing key rotation, retirement and revocation | High |
| [#164](https://github.com/ignaciosp82/VeriTrellis/issues/164) | Minimize sensitive information in shared verification history | High |
| [#165](https://github.com/ignaciosp82/VeriTrellis/issues/165) | Add security diagnostics and audit events for history operations | High |

The last eight issues cover security. Release after verifying legacy evidence, grouped result attribution, matching rules, migration recovery, privacy and benchmark results. Remote publication starts in the following milestone.

### [v0.13.0](https://github.com/ignaciosp82/VeriTrellis/milestone/9) — Shared history through filesystems and Git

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
| v0.14.0 | Persistent GitHub Actions and GitLab CI history | Reproduce regression and recovery in the JavaScript pilot and verify protected publication in VeriTrellis. |
| v0.15.0 | Local and remote PostgreSQL, MySQL, MariaDB and SQL Server | Test concurrent transactions, project isolation, read-only roles and query parity. |
| v0.16.0 | S3 and compatible services, Azure Blob and Google Cloud Storage | Validate temporary identities, conditional writes, retries, transfer volume and cost. |
| v0.17.0 | Retention, backups, migration and recovery | Restore and migrate without loss, verify protected releases and rehearse key rotation. |
| v0.18.0 | Historical analytics, interactive reports, gates and MCP queries | Reconcile metrics with raw attempts and enforce privacy and query permissions. |
| v0.19.0 | External provider protocol and additional adapters | Publish conformance tests and evaluate HTTP, SFTP, WebDAV and OCI storage. |

An implementation requires its own tracked issue and OpenSpec change. The sequence can change as provider demand, security guarantees and benchmark results become clearer.

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Define a goal for each release and group issues by relevance and priority. There is no fixed issue limit.
- Defer secondary improvements if they would delay a release. Urgent fixes can ship in a patch release.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
