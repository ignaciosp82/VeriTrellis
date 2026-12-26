## 1. Candidate and stable assessments

- [x] 1.1 Resolve importer findings in [#219](https://github.com/ignaciosp82/VeriTrellis/pull/219) and check [main](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51929500925).
- [x] 1.2 [Build rc.2](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51930737333) and [assess it](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51931185733) against v0.10.0.
- [x] 1.3 [Publish all six packages](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51931688855) from the same commit. The [stable assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51932168144) approved 283 verified criteria with 67 added checks and two revised checks (EXE-008-01 and SEC-003-02). No failures, regressions, missing evidence or waivers.

## 2. Downstream verification

- [x] 2.1 Update both template pins and the design history. Replay candidate and stable regression and recovery PRs, three stable platforms and the failing push in the [JavaScript pilot](../../../../examples/downstream-js/README.md#pilot-validation).
- [x] 2.2 Verify GitLab CE 19.6.3 merge request jobs 2 (REGRESSION) and 3 (FIXED) with Runner 19.7.0 and the official stable Linux amd64 archive. Exclude the initial push without a parent, whose regression gate was indeterminate. Validate all four offline scenarios across ten jobs.
