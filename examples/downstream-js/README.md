# VeriTrellis JavaScript pilot

This example uses Node's built-in test runner and maps a discount scenario to one verification profile.

Copy `.github/workflows/verify.yml`, `ci_verify.py` and `release.toml` into your repository, with the helper and the policy at the root. The workflow pins `v0.11.1` from the VeriTrellis release repository, including verification evolution in `vt report` (OpenSpec requirement `RPT-004`). To use a different release or mirror, set `VT_VERSION` and `VT_RELEASE_REPOSITORY`. Older versions can still verify the project and report that evolution is unavailable. For a public release or a private release in the current repository, use the built-in Actions token. For a different private source repository, supply a narrowly scoped, read-only `VT_RELEASE_TOKEN`, or mirror the original archives and checksum manifest as same-repository release assets. Commit the project's `veritrellis.toml`, specs and test mappings.

Pushes run on Linux x64, Windows x64, and macOS Arm64. Pull requests and the intentional `demo/failing-discount` case run on Linux x64. Keep the example's `.gitattributes` so checkout and verification agree on line endings on Windows. This example uses a local trusted Node command.

For pull requests, the job verifies the first parent of GitHub's proposed merge commit and then the proposed merge itself in the same workspace. Pushes verify the first parent of the pushed commit and then the commit. A failing baseline can provide recovery evidence. The job summary lists the affected requirements, outcome changes and evidence gaps reported by `vt`. Its artifact link downloads both available plans, the HTML and JSON reports, the gate decision and the badges, even when verification fails. HTML links each available outcome to the evidence row.

## Replay a committed change locally

Use a trusted project with Git, Python 3.11+, Node and `vt` on PATH. Copy
[local_verify.py](local_verify.py) alongside [ci_verify.py](ci_verify.py)
at the root of the consumer repository. Commit the project configuration,
policy, tests and specifications. Run these commands from that repository.

```sh
python local_verify.py verify
python local_verify.py summary
```

The local helper checks HEAD and its first parent in a disposable clone.
Uncommitted edits and the original SQLite database stay outside that clone.
The helper runs project commands with your local permissions. Review both
revisions first. A first commit has no comparison base, so the example
policy returns `INDETERMINATE` and verification exits unsuccessfully.

Each run prints its own report directory under the current worktree's Git
directory, in `vt-reports/<commit>/<run>`. Simultaneous runs reserve separate
directories. The summary reads the highest reserved number for HEAD,
even if an older run finishes later. If that run is still in progress,
wait for it to finish before requesting the summary. Keep any reports
you need before removing a linked worktree. The temporary database is discarded.

A completed run stores checksums in `completed.json` after the helper
checks HEAD, the gate, its badge and the job exit status. Complete
`FAILED` and `INDETERMINATE` results can still be summarized. If the
latest run was interrupted, its inputs changed, or it predates the
completion file, rerun `python local_verify.py verify`. The summary
never falls back to an older pass. These local checks detect accidental
changes and provide no proof of authorship.

Reserve `ci_verify.py verify` for disposable CI checkouts. It switches
revisions in place and needs a fresh output directory outside the project
via `RUNNER_TEMP` or `--directory`. Otherwise its own plans can block
verification and the checkout may end up detached.

## Quality gate and badges

After the reports, the helper runs `vt gate --policy release.toml` and `vt badges --policy release.toml` against the same base. The [policy](release.toml) requires every requirement to be verified and no regressions. The gate decides the job: it passes only when the gate exit code, `vt-gate.json` and the gate badge all say `PASSED`. A confirmed regression or failing check is `FAILED`. Missing base evidence is `INDETERMINATE` and also fails the job, as the [quality gates](../../docs/quality-gates.md) documentation describes. That covers a first commit, a baseline that could not be verified or a pull request that adds a mapped check to an existing criterion. A new criterion whose check passes does not block the gate, as described in [changes in scope](../../docs/quality-gates.md#changes-in-scope). Supply the missing baseline or review the required rules in `release.toml`. A dated exception can waive a confirmed violation only. The job summary shows the decision and each rule. The `vt-badges/` directory holds the SVG and Shields JSON files and a README that links them to `vt-report.html` in the same artifact. See [vt badges](../../docs/cli/badges.md) to publish them.

## GitLab CI

Copy `.gitlab-ci.yml`, `ci_verify.py` and `release.toml` to the project root and use a Linux x64 runner. In the project's Generic Package Registry, create package `veritrellis`, version `v0.11.1`, containing the original `vt_0.11.1_linux_amd64.tar.gz` and `SHA256SUMS.txt` from the official release. The job downloads both with its own `CI_JOB_TOKEN` and checks the archive before running `vt`. [Generic Package Registry documentation](https://docs.gitlab.com/user/packages/generic_packages/)

A detached merge request compares the GitLab diff base with the proposed source revision. Merged results and merge trains compare the first parent with the proposed merge commit. The job keeps both revisions in one workspace so evidence can be compared, and gates on the proposed revision with `vt gate`. Read the evolution and the gate decision in the job log or the **VeriTrellis evidence** artifacts, which include Markdown, HTML, JSON, the available plans, `vt-gate.json` and `vt-badges/` on both success and failure. Push pipelines compare their checked-out revision with its first parent. [GitLab merge request pipelines](https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/)

## Pilot validation

With `v0.11.1-rc.1` and `v0.11.1` from the official releases, `vt` recorded a regression (`PASSED` → `FAILED`) and a recovery (`FAILED` → `PASSED`) in the [JavaScript pilot](https://github.com/ignaciosp82/VeriTrellis-js-pilot), which runs this template. Each pull request run uploaded both plans, HTML and JSON reports, the gate decision and badges. The GitLab template recorded the regression and recovery with `v0.11.1` in merge request pipelines on a disposable GitLab CE 19.6.3 instance with GitLab Runner 19.7.0 using the shell executor inside a dedicated Node 24 Bookworm container.

- [Candidate regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51977002827)
- [Candidate recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51977007166)
- [Stable regression](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51980978588)
- [Stable recovery](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51980979347)
- [Stable push on Linux, Windows and macOS](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51980964634)
- [Stable push with the failing discount](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/51980967090)
