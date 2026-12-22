## Context

DESIGN 13.1 sketched `mutation.report = "mutations.json"`, a file read from the project. Every other native format runs the tool in an approved execution instead, which ties the result to the revision.

## Decisions

- **A result format, not a file import.** A committed or leftover file does not prove which revision it describes. The command writes the report to a new directory for each run, as with JUnit XML, so approval, revision, freshness, history, gates and bundles work without new rules. A report computed in another CI job travels as an evidence bundle.
- **One schema.** The mutation testing report schema is versioned, documented and shared by the Stryker family. PIT and other formats stay out until someone needs them.
- **Score from the issue.** Killed / (killed + survived). Timeouts and uncovered mutants are shown apart instead of being folded into the score as Stryker does, and the documentation says the numbers can differ. The comparison uses integers, and the displayed score is rounded down, so a survivor never shows as 100%.
- **Incomplete runs.** Pending mutants and runtime errors mean that mutants have no verdict, so the check is `ERROR` even with a perfect score. Timeouts, compile errors and ignored mutants are normal in a finished run and do not block it.
- **Explicit threshold.** Any default would either pass weak suites or fail most projects, so the profile is blocked until the project chooses. The threshold is part of the plan and of the portable context, like `security.minimum_severity`.
- **Selector is the mutated path.** The report must cover only that file or directory, which prevents crediting a criterion with the score of other code.
- **Bounded details.** Killed mutants are only counted. The rest are listed up to 100, survivors first, with the number omitted.
- **Own column.** `mutation_json` (schema 11) instead of reusing `scan_json`, whose consumers count dependency scans.

## Risks

- Uncovered code does not lower the score. The count is always shown next to it.
- Stryker writes its default reports and temporary directory into the worktree. The documentation says what to ignore.
