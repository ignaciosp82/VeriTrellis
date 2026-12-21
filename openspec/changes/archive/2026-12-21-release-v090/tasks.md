## Release

- [x] Review main, fix the findings, publish the candidate and check the packages.
- [x] Verify regression and recovery using the candidate.
- [x] Assess both tagged revisions with the official candidate.
- [x] Publish stable from the tested commit and verify its archives.
- [x] Exercise the stable templates and refresh pilot evidence.
- [x] Update documentation and validate the release change.

## Candidate

[PR #120](https://github.com/ignaciosp82/VeriTrellis/pull/120) fixed the govulncheck details of the interactive report and an OSV-Scanner parsing regression. [Main CI](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50890123356) and [the six native builds](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50892580564) passed at 98702284. The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50894615255) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50894609656).

[The assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50897308391) returned APPROVED against v0.8.0. All 89 requirements and 205 criteria were verified, with 28 additions and no failures, regressions, missing evidence or waivers. An [earlier run](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50894605881) was also APPROVED but ended red: its workflow expected 27 additions, a count taken from an offline rehearsal that could not run the live Go scan.

## Stable release

The [v0.9.0 workflow](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50899956421) built and tested Windows, Linux and macOS binaries for amd64 and arm64 from the rc.1 commit. All six downloaded archives matched the SHA-256 manifest, and the Linux amd64 binary reports Go 1.27.5.

- GitHub Actions passed the [three-platform matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50901401391) and recorded the [expected Linux failure](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50901402291).
- The pilot confirmed [REGRESSION](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50901413218) and [FIXED](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50901410643).
- GitLab CE 19.6.3 and Runner 19.7.0 replayed both merge requests with the official Linux amd64 package in a disposable instance.
