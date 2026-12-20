# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

No release is scheduled yet. The next milestone will be chosen from the unscheduled issues.

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Each has one focus and at most five issues, besides the release issue.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
