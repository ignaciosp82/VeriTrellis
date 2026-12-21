## Release

- [x] Validate main, publish the candidate and check the packages.
- [x] Verify regression and recovery using the candidate.
- [x] Assess both tagged revisions with the official candidate.
- [x] Publish stable from the tested commit and verify its archives.
- [x] Exercise the stable templates and refresh pilot evidence.
- [x] Update documentation and validate the release change.

## First candidate

[Main CI](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50761485924) and [the six native builds](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50762559453) passed at f5f9f0e. The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50763428209) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50763427544).

[The assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50763380609) returned INCOMPLETE. All 186 candidate criteria passed. Of 216 checks, 188 were comparable and passed, 25 were added for 22 new criteria, and three passed under changed criteria (CI-005-01, CI-006-01 and CI-006-02). No checks were removed. The regression rule was indeterminate.

## Approved candidate

[PR #103](https://github.com/ignaciosp82/VeriTrellis/pull/103) separated verified additions and revisions from missing evidence. [Main CI](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50780766675) and [native packaging](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50781924386) passed at 6d0e33e. The rc.2 pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50783176239) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50783175111).

[The assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50783155807) returned APPROVED against v0.7.0. All 86 requirements and 189 criteria were verified. The 219 checks included 188 comparable passes, 28 additions and three revised checks. No failures, regressions, missing evidence or waivers were recorded.

## Stable release

The [v0.8.0 workflow](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50784135563) built and tested Windows, Linux and macOS binaries for amd64 and arm64 from the approved rc.2 commit. All six downloaded archives matched the SHA-256 manifest.

- GitHub Actions passed the [three-platform matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50784960763) and recorded the [expected Linux failure](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50784965670).
- The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50784971222) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50784972303).
- GitLab CE 19.6.3 and Runner 19.7.0 replayed both merge requests with the official Linux amd64 package in a disposable instance. Job 1 recorded REGRESSION and job 2 recorded FIXED.
- Rebuilt all four receipt sets from ten jobs. The validator checked the downloaded ZIP digests, plans, current evidence, report anchors, gate decisions and badges.
- The published Windows amd64 CLI verified all nine mapped checks for the pilot receipts, template gate, CLI documentation and agent reference in an isolated checkout.
