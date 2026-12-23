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

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Define a goal for each release and group issues by relevance and priority. There is no fixed issue limit.
- Defer secondary improvements if they would delay a release. Urgent fixes can ship in a patch release.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
