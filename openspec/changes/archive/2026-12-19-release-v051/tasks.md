## Release

- [x] Review main for bugs before the candidate.
- [x] Publish the official v0.5.1 candidate and verify the release checks.
- [x] Verify regression and recovery on the official candidate using vt in the JavaScript pilot.
- [x] Publish the stable release from the candidate commit and verify regression and recovery with it.
- [x] Pin the GitHub Actions and GitLab CI templates to v0.5.1.
- [x] Repeat the pilot jobs with the new templates and refresh the pilot receipts.
- [x] Archive the change.

- [Candidate packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50376662124) (attempt 2; Windows arm64 could not download Python in attempt 1)
- [Candidate CI and self-verification](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50374988812)
- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50380480404) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50380485603)
- [Stable packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50474421657)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50474873147) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50474877871)
- [Stable push matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50474861443) and [failing discount](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50474863685)
