## Context

Every approved run inserts one `verification_evidence` row per criterion with its revision, profile, selector, result, plan hash (which covers command, executable, platform and environment) and, since schema 7, the portable and strict context hashes. Imported rows keep the exporter's strict context but have no plan or environment hash. A batch run shared by several criteria writes one row per criterion.

## Decisions

- **Subcommand of history.** Flaky detection reads attempts, which is what `vt history` shows, so it is a mode of that command (`--flaky`) next to `--trend` rather than a new top-level command. `--all` only applies to it.
- **Group key.** Check = criterion, profile and selector, the key `vt history` already uses for `previous_result`. Context = plan hash for local evidence and strict context for imported evidence. Any change to command, executable, platform, image or (locally) environment starts a new group, which is how "split observations after a context change" is met. The number of contexts of a check on one revision is reported so the split is visible.
- **Statuses.** Only PASSED and FAILED are decisive. `FLAKY` needs both and at least `minimum_attempts` decisive attempts; `UNCONFIRMED` is the same mix below the minimum; `NO_OUTCOME` has no decisive attempt (timeouts, errors, skips); `CONSISTENT` is the rest. Timeouts and `ERROR` are listed separately and never make a check flaky, so a timeout-only sequence is not flagged.
- **Bounded output.** Without `--all`, consistent groups without execution errors are only counted. The MCP tool always uses that view, following the bounded-response convention (13.15).
- **Default minimum 5**, as in the DESIGN example; 1 is rejected because one attempt cannot be mixed.
- **Per criterion, not per shared run.** Evidence does not record which batch run produced it, so a flaky command shared by three criteria is flagged three times. Each flag is still correct for its criterion's evidence. Recording a run ID would need a schema change and is left for later.

## Risks

- A shared batch run counts once per criterion, not once per command.
- Imported evidence has no environment hash, so two exporters with the same platform and executable but different environments are compared as one context.
- Flags are informative only; status, gates and badges still use the latest attempt.
