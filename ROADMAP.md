# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

| Release | Goal | Issues |
| --- | --- | --- |
| [v0.10.0](https://github.com/ignaciosp82/VeriTrellis/milestone/6) | Test quality and MCP for agents: mutation reports and their badge, approved verification requests, mapping proposals and manual evidence through MCP, and test suggestions for uncovered criteria. | [#49](https://github.com/ignaciosp82/VeriTrellis/issues/49), [#50](https://github.com/ignaciosp82/VeriTrellis/issues/50), [#53](https://github.com/ignaciosp82/VeriTrellis/issues/53), [#54](https://github.com/ignaciosp82/VeriTrellis/issues/54), [#64](https://github.com/ignaciosp82/VeriTrellis/issues/64), [#122](https://github.com/ignaciosp82/VeriTrellis/issues/122) |

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Define a goal for each release and group issues by relevance and priority. There is no fixed issue limit.
- Defer secondary improvements if they would delay a release. Urgent fixes can ship in a patch release.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
