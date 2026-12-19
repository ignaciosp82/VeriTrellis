## Why

The dependency scan pilot covers npm lockfiles only, and VeriTrellis does not check its own Go dependencies. Issue #46 asks for govulncheck on VeriTrellis's `go.mod` as a second ecosystem, with a pinned scanner and deterministic fixtures for pass and violation.

## What Changes

- Add `examples/go-vulncheck`: govulncheck v1.11.0 pinned through a `tool` directive, an offline database built from a committed Go advisory, and fixture modules for a fixed, a vulnerable and an imported-but-not-called dependency.
- Validate govulncheck's JSON stream before applying policy: pinned version, symbol-level source scan, the database actually read, scanned module and advisories referenced by findings.
- Self-verification records two checks: the policy for VeriTrellis's own module and the fixture checks.

## Capabilities

### Modified Capabilities

- dependency-security: new requirement SEC-002 for VeriTrellis's own Go module.

## Impact

The new example, self-verification profiles and mappings, the dependency security specification, DESIGN 13.2, README and the dependency scanning and self-verification guides. No change to vt's Go code or CI workflow.
