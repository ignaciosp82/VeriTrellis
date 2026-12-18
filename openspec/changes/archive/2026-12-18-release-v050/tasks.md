## Release

- [x] Review main for bugs before the candidate (issue #71, fixed in PR #72).
- [x] Publish the official v0.5.0 candidate and verify the release checks.
- [x] Verify regression and recovery on the official candidate using vt in the JavaScript pilot.
- [x] Publish the stable release from the candidate commit and verify regression and recovery with it.
- [x] Pin the GitHub Actions and GitLab CI templates to v0.5.0.
- [x] Repeat the pilot jobs with the new templates and refresh the pilot receipts.
- [x] Archive the change.

- [Candidate packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50326087875)
- [Candidate CI and self-verification](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50324130368)
- [Stable packaging and publication](https://github.com/ignaciosp82/VeriTrellis/actions/runs/50328965506) (attempt 3; macOS arm64 had no hosted runner in attempts 1 and 2)
- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50327494129) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50327494089)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50367950794) and [recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50367955030)
- [Stable push matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50367943315) and [failing discount](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/50367944386)
