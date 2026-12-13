# VeriTrellis JavaScript pilot

This example uses Node's built-in test runner and maps a discount scenario to one verification profile.

Copy the workflow in `.github/workflows/verify.yml` into your repository and set `VT_VERSION` and `VT_RELEASE_REPOSITORY`. For a public release or a private release in the current repository, use the built-in Actions token. For a different private source repository, supply a narrowly scoped, read-only `VT_RELEASE_TOKEN`, or mirror the original archive and checksum manifest as same-repository release assets. The workflow runner is Linux x64 and the checked-out project should commit its `veritrellis.toml`, specs and test mappings.

The job installs the verified executable into runner temporary storage, verifies on a clean revision, and uploads the HTML and JSON reports. The profiles may require project-specific runtime setup. This example uses a local trusted Node command.

## Pilot validation

The private pilot ran this workflow with `v0.2.0-rc.1`. Both runs uploaded the verification plan and the JSON and HTML reports as `vt-verification`.

- On `main`, `vt` recorded `PASSED` for `DIS-001-01` and the workflow succeeded. [Passing run](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49143210246)
- On `demo/failing-discount`, the implementation accepted a negative discount. The same test and scenario produced `FAILED` evidence and the workflow failed. [Failing run](https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/49143213839)
