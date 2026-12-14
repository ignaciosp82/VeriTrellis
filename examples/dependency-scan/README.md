# Offline dependency policy pilot

Run from the repository root with Git, Go and Python with pytest on PATH.
Use a disposable output directory outside the checkout.

```sh
go build -o /tmp/vt ./cmd/vt
python examples/dependency-scan/pilot.py /tmp/vt /tmp/dependency-scan
```

The harness commits a temporary copy with the SEC-001 specification, previews
and approves its three test profiles, and checks the evidence in vt.json.
CI retains that report and the three decision files in vt-self-verification.

| Scenario | Input | Evidence |
| --- | --- | --- |
| SEC-001-01 | Advisory for a different version | PASSED |
| SEC-001-02 | DEMO-001 affecting vt-demo 1.0.0 | FAILED |
| SEC-001-03 | Incomplete scanner response fixture | ERROR |

scan.py supports one exact direct dependency in an npm v3 lockfile and uses
synthetic local catalogs only. A successful process returns a JSON object with
a completion flag, dependency, version and findings. The pytest fixture checks
the response before the test asserts policy. High and critical findings fail
the test. Launch failures, nonzero exits and invalid output fail setup. The
outer vt profile enforces a 30-second timeout. The third case substitutes an
incomplete response to exercise the error path deterministically.

The harness succeeds when all three outcomes match. Project self-verification
also tests the threshold and malformed input in check_policy.py. Production
advisory feeds, version ranges and transitive dependencies are outside this pilot.
