## 1. Delivery

- [x] 1.1 Build six candidate archives and verify the checksum manifest.
- [x] 1.2 Run the host smoke tests and compare nested imports.
- [x] 1.3 Validate the published candidate and stable release, refresh pilots and archive.

## Release evidence

- The [candidate build](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51976459013) packaged six targets at `e3f08ab`. The [candidate assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51976990664) approved 288 criteria against v0.11.0, with seven added checks and no waivers, failures, regressions or missing evidence.
- The [stable build](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51977638295) used the same commit. GitHub acquired a macOS ARM64 runner on the second attempt. All six downloaded archives matched the SHA-256 manifest. The [stable assessment](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51980961509) independently approved all 288 criteria.
- GitLab CE 19.6.3 and Runner 19.7.0 recorded REGRESSION in merge request job 1 and FIXED in job 3 using the stable Linux amd64 release. Job 2 was the initial push without a parent. Its indeterminate gate is excluded from the merge request scenarios.
- The [JavaScript pilot](../../../../examples/downstream-js/README.md#pilot-validation) reproduced regression and recovery on both versions. The stable push passed on all three platforms on attempt 2 after runner capacity prevented the first macOS job from starting. The failing push was rejected. All four offline scenarios validated ten provider jobs.
