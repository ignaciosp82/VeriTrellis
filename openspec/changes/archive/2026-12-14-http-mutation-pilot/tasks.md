## Implementation

- [x] Implement the isolated HTTP mutation pilot and its outcome report.
- [x] Verify detection, survival, and execution error handling using vt.
- [x] Document the pilot, archive the change, and prepare the PR.

Approved vt runs recorded `PASSED` for `MUT-001-01` and `MUT-001-02`. In the isolated example, `HTTP-001-01` still passed and `HTTP-002-01` verified the expected `KILLED`, `SURVIVED`, and `ERROR` classifications. A failing baseline prevented mutation execution, and the original checkout files remained unchanged.
