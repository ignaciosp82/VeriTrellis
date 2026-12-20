## 1. Analysis
- [x] 1.1 Add `quality.minimum_attempts` with validation (2 to 1000, default 5)
- [x] 1.2 Group attempts by check, revision and execution context and classify them
- [x] 1.3 Add `vt history --flaky [--all] [--format text|json]` with evidence links and a separate execution error list

## 2. MCP
- [x] 2.1 Add the read-only `get_flaky_checks` tool returning the default JSON

## 3. Validation and documentation
- [x] 3.1 Replay stable, mixed, timeout-only and context-changing sequences through real approved runs (TestFlakyChecks)
- [x] 3.2 Compare the MCP result with the CLI and check the database is unchanged
- [x] 3.3 Document the CLI, configuration, architecture, MCP, README, DESIGN, agent skill and site
- [x] 3.4 Map the scenarios in specs/test-mappings.yaml with a `flaky-checks` profile
