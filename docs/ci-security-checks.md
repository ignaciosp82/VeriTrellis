# Static analysis and dependency checks in CI

This [#208 review](https://github.com/ignaciosp82/VeriTrellis/issues/208) covers [main CI](../.github/workflows/ci.yml) and the [dependency check fixtures](../.github/workflows/dependency-checks.yml). No new scanner or vt adapter is required.

## Which checks examine VeriTrellis?

| Check | Input and scope | Limits |
| --- | --- | --- |
| `go vet ./...` | Root module packages on Linux, Windows and macOS with the Go version from go.mod and CGO disabled | Detects selected suspicious constructs. Does not scan advisories, secrets, nested modules or other build tags. |
| `go mod verify` | Downloaded modules for the root, scanner tool and two fixture projects | Checks local cache integrity. Changes to trusted checksums still require human review. |
| `go-live` (SEC-005-04) | VeriTrellis Go sources against the public Go vulnerability database in Linux self-verification | Supplies the live security badge. Symbol reachability depends on build context and analyzer coverage. Other platforms and test-only tools need separate review. |
| SEC-002-01 | VeriTrellis Go sources against committed records | Reproducible policy exercise with a deliberately small advisory set. |
| SEC-002-02/03 and the Linux fixture job | Synthetic modules with known Go dependency versions and unavailable data | Check scanner interpretation and errors. A green fixture job permits the expected vulnerable example. |
| SEC-001/003 and the [OSV pilot](../examples/dependency-scan/README.md) | Recorded adapter output plus a real OSV-Scanner run against example npm lockfiles and local records | Exercise findings, errors and timeouts. They give no assurance about dependencies used to build VeriTrellis. |

The OSV pilot verifies the Linux v2.8.0 binary against the SHA-256 pinned in CI before execution. Review the release checksum and version together when updating it. The [Go pilot](../examples/go-vulncheck/README.md) pins govulncheck v1.11.0 in the tool module and checks its reported version. Review go.mod and go.sum changes, keep Go checksum verification enabled and rerun the fixtures on upgrades. The Linux job also rejects tracked module changes after downloads.

## Interpreting failures

- **Finding.** For a live called vulnerability, block approval, identify the affected module, version and call path, upgrade or remove the vulnerable use and rerun the live scan. Investigate vet diagnostics at the reported source location. Fix the issue or document a reviewed false positive before proceeding.
- **Unavailable or invalid.** Treat a missing database, timeout, malformed report, checksum mismatch or scanner failure as incomplete verification. Check the service, inputs and tool version. Investigate integrity failures before retrying. Never regenerate trusted sums just to clear CI. Rerun on the same revision after recovery. Keep the prior published snapshot identified by its revision. Offline success cannot authorize the new revision.
- **Fixture mismatch.** Inspect the named failing case. A tool crash in the finding case fails the job. The missing database case accepts only the pinned scanner's Linux diagnostic for the absent database directory. Review diagnostic changes during upgrades.

For maintained fixtures, run the workflow's module download and verification step first. Then run the following from the repository root on Linux:

```sh
GOTOOLCHAIN=local GOPROXY=off python3 -B examples/go-vulncheck/check_ci_outcomes.py
```

Expect CLEAN for oauth2 v0.27.0, FINDING for GO-2025-3488 at v0.26.0 and ERROR for the missing database. All three expectations must hold. The workflow runs on relevant module, fixture and CI changes and can be dispatched manually. Normal CI continues to check the live module independently.

## Remaining gaps

[Issue #61](https://github.com/ignaciosp82/VeriTrellis/issues/61) tracks additional ecosystems, secret scanning and deeper static analysis. Review CI action dependencies, Python and npm tooling, alternate build configurations and nested example modules separately. Adding a detector requires its own policy, pin and integrity check, fixtures, error handling and maintenance plan.
