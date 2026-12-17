## Release

- [x] Publish the official v0.4.0 candidate and verify the release checks.
- [x] Verify regression and recovery on the official candidate using vt in the JavaScript pilot.
- [x] Publish the stable release from the candidate commit and verify regression and recovery with it.
- [x] Pin the GitHub Actions and GitLab CI templates to v0.4.0.
- [x] Repeat the pilot jobs with the new templates and refresh the pilot receipts.
- [x] Archive the change.

- [Candidate packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50100325215)
- [Candidate CI and self-verification](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50096661732)
- [Stable packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50109241806)
- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118442842) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118443191)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118642405) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118643845)
- [Stable push matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118430967) (attempt 2; the first attempt had no macOS arm64 runner) and [failing discount](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50118429681)

GitLab CE 19.6.3 with GitLab Runner 19.7.0 (Docker executor) ran the template's merge request pipelines with the official `v0.4.0` package from the Generic Package Registry. Job 1 recorded `REGRESSION` (`PASSED` → `FAILED`) and failed. Job 2 recorded `FIXED` (`FAILED` → `PASSED`) and succeeded.
