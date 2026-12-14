## Implementation

- [x] Implement and document the GitLab CI template.
- [x] Verify revision selection, regression, recovery and artifact retention with vt.
- [x] Document the pilot result and prepare the VeriTrellis PR.

Approved vt runs recorded `PASSED` for `CI-006-01` and `CI-006-02`. The JavaScript pilot ran in a local GitLab CE 19.6.3 project using GitLab Runner and the official `v0.3.0` package from its Generic Package Registry. Job 1 recorded `REGRESSION` (`PASSED` → `FAILED`) and failed with exit status 1. Job 2 recorded `FIXED` (`FAILED` → `PASSED`) and succeeded. Both uploaded plans, a Markdown summary, and JSON and HTML reports. The evidence links were confirmed in both HTML artifacts.
