# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

| Release | Focus |
| --- | --- |
| [v0.5.0](https://github.com/ignaciosp82/VeriTrellis/milestone/1) | Evidence and change analysis: release JUnit XML results, OSV dependency scanning, evidence portability, the verification trend and indirect impact, plus the JUnit follow-ups. |
| [v0.6.0](https://github.com/ignaciosp82/VeriTrellis/milestone/2) | Bounded MCP responses and visible trends: paginated status queries, a trend MCP tool and a trend chart in the HTML report. |
| [v0.7.0](https://github.com/ignaciosp82/VeriTrellis/milestone/3) | Security and CI end to end: native scanner results, a Go pilot with govulncheck, a security badge and gates in the downstream templates. |

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Each has one focus and at most five issues, besides the release issue.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
