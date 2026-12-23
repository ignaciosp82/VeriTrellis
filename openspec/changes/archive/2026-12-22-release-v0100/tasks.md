## Release

- [x] Review main, fix the findings, publish the candidate and check the packages.
- [x] Verify regression and recovery using the candidate.
- [x] Assess both tagged revisions with the official candidate.
- [x] Publish stable from the tested commit and verify its archives.
- [x] Exercise the stable templates and refresh pilot evidence.
- [x] Update documentation and validate the release change.

## Candidate

[PR #129](https://github.com/ignaciosp82/VeriTrellis/pull/129) and [PR #131](https://github.com/ignaciosp82/VeriTrellis/pull/131) fixed the findings of the two reviews: the Python test inventory, a crash on malformed mapping files, and an approved request that lost its outcome while another command held the database. Main CI passed at 4efef33. The [candidate workflow](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51139903025) published rc.2 after one rerun for a macOS arm64 runner. The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51147109506) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51147112104).

[The assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51147075621) returned APPROVED against v0.9.0. All 95 requirements and 225 criteria were verified, with 26 additions and no failures, regressions, missing evidence or waivers.

## Stable release

The [v0.10.0 workflow](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51148924694) built and tested Windows, Linux and macOS binaries for amd64 and arm64 from the rc.2 commit. The macOS arm64 job got a runner on its third attempt. All six downloaded archives matched the SHA-256 manifest, and the Linux amd64 binary reports Go 1.27.5.

- The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51164991216) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51164996440).
- GitHub Actions passed the [three-platform matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51164958091) and recorded the [expected Linux failure](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51164965007).
- GitLab CE 19.6.3 and Runner 19.7.0 replayed both merge requests with the official Linux amd64 package in a disposable instance. Two earlier jobs failed before running vt because the image download was cut off, and are not used.
