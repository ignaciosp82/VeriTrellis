# Go dependency policy with govulncheck

VeriTrellis checks its own Go module with
[govulncheck](https://go.dev/doc/security/vuln/), the Go team's scanner, as part
of [self-verification](../../docs/self-verification.md). It needs only Go and
Python with pytest. The native `go-live` profile (SEC-005-04) uses the public database and supplies the security badge. The following offline checks use committed advisories and run separately. From the repository root:

```sh
python -m pytest examples/go-vulncheck/policy.py   # VeriTrellis's own module
python examples/go-vulncheck/check_vulncheck.py    # pass, violation and error fixtures
```

| Scenario | Input | Self-verification check |
| --- | --- | --- |
| SEC-002-01 | VeriTrellis's `go.mod` and code | `policy.py::test_go_module` passes when no vulnerable symbol is called |
| SEC-002-02 | `fixed/` calls `jws.Verify` from `golang.org/x/oauth2 v0.27.0`; `violation/` calls it from `v0.26.0`, affected by GO-2025-3488 | `go-vulncheck-fixtures` expects no finding, then the finding in `expected-violation.json` |
| SEC-002-03 | No database, an empty database, another scanner version, inconsistent output | `go-vulncheck-fixtures` expects an error, never a pass |

## How it works

govulncheck v1.11.0 is pinned by the `tool` directive in `tools/go.mod`, with
its checksums in `tools/go.sum`, and runs as `go tool govulncheck` from that
module. There is no separate install step, and Go verifies the download.

vulncheck.py builds a vulnerability database for each run from the OSV records
in `advisories/`, in the layout govulncheck reads with `-db file://...`
(`index/db.json`, `index/modules.json`, `ID/<id>.json`). The fixture is the
[OSV.dev copy of GO-2025-3488](https://osv.dev/vulnerability/GO-2025-3488),
unchanged, so results do not drift when the public database changes. It then
runs `govulncheck -format json` in source mode on one module.

govulncheck analyzes calls. A finding counts when the code calls a vulnerable
function; a vulnerable module that is only required or imported is listed under
`not_called` and does not fail. The Go database has no severity, so every
called vulnerability fails.

Before policy is applied, vulncheck.py checks that:

- govulncheck exited 0, which it does in JSON mode whether or not it finds
  anything; any other exit is an error;
- it reports the pinned version at symbol level in source mode;
- the database it read has the modification time of the committed records.
  govulncheck treats an empty or unreadable directory as a database without
  advisories and would report a clean scan;
- the packages scanned belong to the requested module;
- every finding names an advisory the scan loaded and a module version it scanned.

In policy.py, a called vulnerability fails the test with the findings, which
vt records as FAILED. An invalid scan fails the pytest fixture instead, which vt
records as ERROR. Verification writes nothing to the worktree, which vt requires
to stay clean.

## Updating the scanner or advisories

1. In `tools/`, run `go get -tool golang.org/x/vuln/cmd/govulncheck@<version>`
   and change `SCANNER_VERSION` in vulncheck.py.
2. Run check_vulncheck.py and the policy test.

To add an advisory, copy the published OSV record unchanged into
`advisories/<id>.json`. The fixture database only knows these records: it
proves the check works, not that VeriTrellis is free of every published Go
vulnerability. To scan against the live database, run
`go tool govulncheck -C ../.. ./...` from `tools/`.
