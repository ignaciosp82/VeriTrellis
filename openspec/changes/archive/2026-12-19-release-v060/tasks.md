## Release

- [x] Review main for bugs before the candidate.
- [x] Publish the official v0.6.0 candidate and verify the release checks.
- [x] Verify regression and recovery on the official candidate using vt in the JavaScript pilot.
- [x] Publish the stable release from the candidate commit and verify regression and recovery with it.
- [x] Pin the GitHub Actions and GitLab CI templates to v0.6.0.
- [ ] Repeat the pilot jobs with the new templates and refresh the pilot receipts.
- [x] Archive the change.

- [Candidate CI and self-verification](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50502619189) (attempt 2; the macOS job stalled in attempt 1)
- [Candidate packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50506206512)
- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50506616424) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50506616624)
- [Stable packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50509281712)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50509894050) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50509894568)
- [Stable push matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50509889495) and [failing discount](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50509890526)
