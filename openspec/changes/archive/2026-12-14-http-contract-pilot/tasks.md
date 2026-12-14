## Implementation

- [x] Implement the HTTP service, OpenAPI contract and mapped test.
- [x] Verify passing and failing revisions using vt and confirm the regression evidence.
- [x] Document the pilot, archive the change and prepare the PR.

Approved vt runs recorded `PASSED` for `CTR-001-01` and `CTR-001-02`. In the isolated pilot, `HTTP-001-01` passed on `dddbd64` and failed on `4fe09a9`, whose implementation omitted `version`. The HTTP contract check identified the missing required property. `vt report` classified the result as `REGRESSION` and produced JSON and HTML with evidence for both revisions.
