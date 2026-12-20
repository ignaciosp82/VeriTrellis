## Decisions

- Use govulncheck, maintained by the Go team. It reads Go modules directly and reports whether vulnerable functions are called. OSV-Scanner could read `go.mod` too, but without call analysis.
- Pin the scanner with a `tool` directive in a separate module, `examples/go-vulncheck/tools`. `go tool govulncheck` verifies it against `go.sum` and needs no install step, in CI or locally. A tool directive in the root `go.mod` would add x/vuln and x/tools to the module graph that the scan checks.
- Build the database for each run from committed OSV records, in the v1 layout govulncheck reads from `file://` URLs. vuln.go.dev is not reachable from every environment; the fixture comes from the OSV.dev mirror, unchanged.
- govulncheck exits 0 in JSON mode with or without findings, and treats an empty or unreadable database directory as a database without advisories. Require exit 0 and compare `db_last_modified` with the newest committed record, so a missing or empty database is an error and never a clean scan.
- Fail on symbol-level findings only, govulncheck's own default. Module and package-level findings are reported as `not_called`. The Go database has no severity labels, so there is no threshold; `security.minimum_severity` from #45 applies to OSV-Scanner results.
- Use real scans of fixture modules rather than recorded output: they need only Go, run in a few seconds and stay deterministic through `go.sum` and the fixed database. Invalid outputs are derived in the test.
- Self-verification cannot record a FAILED check and still pass, so the violation fixture is asserted inside `go-vulncheck-fixtures`. The own-module policy runs through vt's pytest format so an invalid scan becomes ERROR, not FAILED.
- Add SEC-002 rather than extend SEC-001: SEC-001 describes vt's handling of any scanner result, SEC-002 the project's own Go module.
