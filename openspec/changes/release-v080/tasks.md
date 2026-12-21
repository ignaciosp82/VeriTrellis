## Release

- [x] Validate main, publish the candidate and check the packages.
- [x] Verify regression and recovery using the candidate.
- [ ] Assess both tagged revisions with the official candidate.
- [ ] Publish stable from the tested commit and verify its archives.
- [ ] Exercise the stable templates and refresh pilot evidence.
- [ ] Update documentation and validate the release change.

## Candidate evidence

[Main CI](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50761485924) and [the six native builds](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50762559453) passed at f5f9f0e. The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50763428209) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50763427544).

[The assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50763380609) returned INCOMPLETE. All 186 candidate criteria passed. Of 216 checks, 188 were comparable and passed, 25 were added for 22 new criteria, and three passed under changed criteria (CI-005-01, CI-006-01 and CI-006-02). No checks were removed. The regression rule remains indeterminate.
