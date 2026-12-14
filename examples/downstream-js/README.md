# VeriTrellis JavaScript pilot

This example uses Node's built-in test runner and maps a discount scenario to one verification profile.

Copy `.github/workflows/verify.yml` and `ci_verify.py` into your repository, with the helper at the root. The workflow pins `v0.3.0` from the VeriTrellis release repository, including verification evolution in `vt report` (OpenSpec requirement `RPT-004`). To use a different release or mirror, set `VT_VERSION` and `VT_RELEASE_REPOSITORY`. Older versions can still verify the project and report that evolution is unavailable. For a public release or a private release in the current repository, use the built-in Actions token. For a different private source repository, supply a narrowly scoped, read-only `VT_RELEASE_TOKEN`, or mirror the original archives and checksum manifest as same-repository release assets. Commit the project's `veritrellis.toml`, specs and test mappings.

Pushes run on Linux x64, Windows x64, and macOS Arm64. Pull requests and the intentional `demo/failing-discount` case run on Linux x64. Keep the example's `.gitattributes` so checkout and verification agree on line endings on Windows. This example uses a local trusted Node command.

For pull requests, the job verifies the first parent of GitHub's proposed merge commit and then the proposed merge itself in the same workspace. A failing baseline can provide recovery evidence. The proposed merge determines the check result. The job summary lists the affected requirements, outcome changes and evidence gaps reported by `vt`. Its artifact link downloads both available plans and the HTML and JSON reports, even when verification fails. HTML links each available outcome to the evidence row.

## Pilot validation

With `v0.3.0-rc.1` and `v0.3.0` from the official releases, `vt` recorded a regression (`PASSED` → `FAILED`) and a recovery (`FAILED` → `PASSED`) in the private JavaScript pilot. Each run uploaded both plans and the HTML and JSON reports.

- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49283231771)
- [Candidate recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49283231164)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49285601337)
- [Stable recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49285604100)

The private pilot validated `v0.2.0-rc.1` on all three platforms. Each passing job recorded `PASSED` for `DIS-001-01`. The failing branch accepted a negative discount, so the same test and scenario produced `FAILED` evidence and the Linux job failed. Both runs retained the verification artifacts.

- [Passing candidate matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49144360215)
- [Expected Linux failure with the candidate](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49144364968)
- [Stable release matrix](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49145094905)
- [Expected Linux failure with the stable release](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49145098050)
