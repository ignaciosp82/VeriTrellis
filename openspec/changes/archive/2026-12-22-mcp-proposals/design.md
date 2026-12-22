## Decisions

- **One permission per kind.** A project can let agents propose links without letting them ask for runs or draft reviews.
- **Same requests.** Proposals reuse the store, approval digest, single claim and audit of MCP-006.
- **Known tests only.** A local inventory lists profile selectors, Go tests and pytest functions by reading files. Other test tools are covered by their profiles. It runs no test framework, so generated or parametrized tests are not found.
- **Text edit, checked by parsing.** Encoding the parsed YAML again would rewrite comments and layout. The edit inserts lines at the parsed positions and is refused unless the result parses to the old document plus the links.
- **The digest covers the file content.** Links need the same commit but not a clean worktree, so a person can apply several and commit once.
- **A person signs the review.** The author comes from `--author`, never from the agent. The request keeps the origin of the draft.

## Risks

- A person can approve observations that they did not check. The review says so before the digest.
- The inventory reads Python by lines, so a test inside a multi-line string can appear as known.
