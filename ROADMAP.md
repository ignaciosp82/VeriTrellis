# VeriTrellis Roadmap

Planned work lives in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), one per release. The design of each capability, its acceptance criteria and what stays out of scope are in [DESIGN.md](DESIGN.md).

## Next releases

| Release | Focus |
| --- | --- |
| [v0.9.0](https://github.com/ignaciosp82/VeriTrellis/milestone/5) | Improve performance on large projects, check Go dependencies for vulnerable calls and make regression and quality gate badges more reliable. |

### Merged for v0.9.0

- [#108](https://github.com/ignaciosp82/VeriTrellis/issues/108) Read govulncheck results natively and publish dependency security evidence.
- [#109](https://github.com/ignaciosp82/VeriTrellis/issues/109) Keep regression and quality gate badges conclusive when evidence proves that new or revised criteria pass.
- [#95](https://github.com/ignaciosp82/VeriTrellis/issues/95) Index SQLite evidence lookups by criterion and recording time.
- [#96](https://github.com/ignaciosp82/VeriTrellis/issues/96) Bound memory use when changed files share impact graph modules.
- [#97](https://github.com/ignaciosp82/VeriTrellis/issues/97) Avoid evaluating the whole project for every MCP requirements page.
- [#98](https://github.com/ignaciosp82/VeriTrellis/issues/98) Reduce memory use and queries when looking for flaky checks.
- [#99](https://github.com/ignaciosp82/VeriTrellis/issues/99) Read only the revisions and evidence needed for a release assessment.
- [#117](https://github.com/ignaciosp82/VeriTrellis/issues/117) Check and record the criteria that share a command together in `vt verify --all`.

Issues without a milestone are [unscheduled](https://github.com/ignaciosp82/VeriTrellis/issues?q=is%3Aissue%20is%3Aopen%20no%3Amilestone). Released versions are listed in [DESIGN.md, Section 16](DESIGN.md#16-delivery-history) and on the [releases page](https://github.com/ignaciosp82/VeriTrellis/releases).

## How work is planned

- A new idea becomes an issue without a milestone. It does not go into this file or into a release directly.
- Only the next two or three releases have milestones. Define a goal for each release and group issues by relevance and priority. There is no fixed issue limit.
- Defer secondary improvements if they would delay a release. Urgent fixes can ship in a patch release.
- A capability that changes behavior gets an OpenSpec change before implementation and is verified with vt before it counts as delivered. Its section in [DESIGN.md](DESIGN.md) links the tracking issues.
- A pull request closes its issue with `Closes #N`. When a milestone is complete, the release is cut following its release issue.
