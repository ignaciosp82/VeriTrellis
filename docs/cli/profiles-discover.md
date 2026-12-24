# vt profiles discover

Propose [reusable profiles](../configuration.md#reusable-profiles) for the tests that no profile runs yet.

## Usage

```text
vt profiles discover [--select <names>] [--image <id>] [--approve <digest>] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--select` | Add exactly these candidates, separated by commas or by repeating the option. Use it to leave some out or to accept an ambiguous one. By default every unambiguous candidate is selected. |
| `--image` | Complete local image ID for the added groups. Required in Docker mode. |
| `--approve` | Add the groups with the digest from the preview. Repeat the same `--select` and `--image`. |
| `--format` | `text` (default) or `json`. |

## Prerequisites

Run [vt init](init.md) in a Git repository. The worktree can have uncommitted changes.

## Examples

```sh
vt profiles discover
vt profiles discover --approve <digest>
vt profiles discover --select go,python-api
```

## Example output

```text
Candidate: go
  Scope: example.org/shop/
  Runner: go-test-json ["go"]
  Tests: 12, such as example.org/shop/cart::TestAdd
  Found in: go.mod
  Note: Each test runs in its own process. Set group_by_package = true if tests of a package can share one.
--- a/veritrellis.toml
+++ b/veritrellis.toml
@@ -12,3 +12,9 @@
 [security]
 execution_mode = "local"
 allow_network = true
+
+[reusable_profiles.go]
+match_prefix = "example.org/shop/"
+command = ["go"]
+result_format = "go-test-json"
+timeout_seconds = 120
Approval: 6ec82f26…
```

The command reads project files that Git tracks or does not ignore. It runs no
project code or test tool, installs nothing and, without `--approve`, changes no file.
Approving appends the shown groups to `veritrellis.toml` and keeps the rest of the
file as it is. A test runs only after a criterion [maps it](../test-mappings.md) and
you approve its plan with [vt verify](verify.md).

| Project files | Proposal |
| --- | --- |
| `go.mod` and `_test.go` files | A `go-test-json` group for the module at the project root, or for each module used by a root `go.work`. Other modules are reported as not supported. |
| `test_*.py` and `*_test.py` files | A `pytest` group for each directory with its own Python project files. It names the file that mentions pytest. |
| Jest, Vitest, Playwright, npm, Maven, Gradle and PHPUnit files | None. These tools need a [command that writes JUnit XML](../configuration.md#junit-xml-reports), so they are listed until the project has a `junit-xml` profile. |

Each scope is the widest prefix that covers only the tests of that runner and does
not overlap an existing group. Tests with a profile are left out, so running the
command again proposes only what is new, and repeating an approved command changes
nothing.

A candidate is ambiguous, and is not selected by default, when:

- No project file mentions pytest, so the tests may use another runner.
- The repository holds several Python projects, which may need different interpreters.
- A mapped test in the scope cannot run in the group and would block full verification.

The timeout is always 120 seconds. Edit it, the command or the [grouping](../configuration.md#grouping-checks) after
applying. The execution mode is never changed: set it as described in
[security](../security.md).

## Exit codes

0 on success, also when there is nothing to propose. 1 on error.

## Common errors

`approval does not match` means that the configuration, the tests or the options
changed since the preview. `vt cannot extend the layout` means that
`reusable_profiles` is written as an inline table: copy the group by hand.

## Related commands

[vt init](init.md) · [vt suggest](suggest.md) · [vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
