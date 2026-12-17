---
name: veritrellis
description: Use vt to inspect requirements, link tests to scenarios, preview verification and report evidence when implementing or checking a specification.
---

# Verify a scenario with VeriTrellis

1. From the project root, run `vt requirement --format json <requirement-id>`. Identify the exact imported criterion ID and the behavior it specifies. If the source changed, preview `vt requirements import` and apply the relevant import with `vt requirements import --apply` before verifying.
2. Identify or write a test that asserts the behavior of that criterion. In a YAML file listed under `[paths].mappings` in `veritrellis.toml`, add its selector to the criterion's `tests` list. Merge with existing entries and preserve other links. A requirement-level test is a reference. Scenario coverage requires a criterion-level link. If the criterion uses manual review, resolve that choice before adding an automated mapping.

   ```yaml
   requirements:
     - id: REQ-042
       criteria:
         - id: SC-042-01
           tests:
             - "example.com/app/internal/auth::TestExpiredTokenIsRejected"
   ```

3. Reuse a profile in `veritrellis.toml` with that exact selector, or configure a profile using the project's runner and result format. Choose a command that selects the mapped test and preserve the project's execution policy.

   ```toml
   [profiles.expired-token]
   selector = "example.com/app/internal/auth::TestExpiredTokenIsRejected"
   command = ["go", "test", "-json", "-count=1", "-run", "^TestExpiredTokenIsRejected$", "./internal/auth"]
   result_format = "go-test-json"
   timeout_seconds = 60
   ```

   For other frameworks that write JUnit XML (Jest, Vitest, Node, gotestsum, Maven, Gradle, pytest), use `result_format = "junit-xml"`, write the report to `{report_dir}` and use the report's `classname::name` as the selector. See the project's configuration documentation for per-tool commands.

4. Reinspect the mapping, then use `vt verify --requirement <requirement-id> --criterion <criterion-id> --profile <name> --dry-run --format json`. For revision-wide verification use `vt verify --changed --base <revision> --dry-run --format json`. Verification requires a clean Git revision. If changes are pending, report the blocker and respect the project's commit workflow.
5. Present the selected criteria, commands and execution mode for approval. Pass the approved digest with `--approve <digest>` in place of `--dry-run --format json`. If the plan changes, preview again. Use `vt report --format json` to report evidence IDs and outcome. Treat a mapping, a preview, and an unavailable or blocked check as pending evidence.
