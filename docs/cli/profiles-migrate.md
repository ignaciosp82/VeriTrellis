# vt profiles migrate

Move repeated standalone profiles into [reusable profiles](../configuration.md#reusable-profiles) that run the same checks.

## Usage

```text
vt profiles migrate [--keep <names>] [--change-arguments] [--approve <digest>] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--keep` | Leave these profiles standalone, separated by commas or by repeating the option. |
| `--change-arguments` | Also migrate Go profiles that name their package by directory, such as `./cart`. Read [evidence and approvals](#evidence-and-approvals) first. |
| `--approve` | Migrate with the digest from the preview. Repeat the same `--keep` and `--change-arguments`. |
| `--format` | `text` (default) or `json`. |

## Prerequisites

Run it in a Git repository with a `veritrellis.toml`. The migration is optional: standalone profiles keep working.

## Examples

```sh
vt profiles migrate
vt profiles migrate --keep checkout
vt profiles migrate --approve <digest>
```

## Example output

```text
Group: go-tests (go-test-json ["go"], 60 seconds, 2 checks)
  add: example.org/shop/cart::TestAdd
  remove: example.org/shop/cart::TestRemove, 90 seconds
Kept: smoke
  reusable groups do not support exit-code.
--- a/veritrellis.toml
+++ b/veritrellis.toml
@@ -10,14 +10,11 @@
...
+[reusable_profiles.go-tests]
+command = ["go"]
+result_format = "go-test-json"
+timeout_seconds = 60
+
+[reusable_profiles.go-tests.checks]
+add = { selector = "example.org/shop/cart::TestAdd" }
+remove = { selector = "example.org/shop/cart::TestRemove", timeout_seconds = 90 }
Mapping files: no change, because names and selectors stay the same.
Same plan: 2 checks. Earlier evidence stays comparable.
Approval: af3aa6f2…
```

Without `--approve` no file changes. Every profile keeps its name, selector and
timeout, so mappings, `--profile` and history still work. Comments move with their
profile. Checks keep running in separate processes: set
a [grouping option](../configuration.md#grouping-checks) yourself if you want to
combine them.

vt migrates `go-test-json`, `pytest` and `junit-xml` profiles when at least two share
the executable or command, the format and the image. It keeps a profile, and says why,
when:

- Its format has no reusable form, or no other profile shares its settings.
- Its command has custom arguments, such as `-tags`, or its selector is a subtest.
- It is a Go profile of 600 seconds or more without the `-timeout` that a group adds.
- It has other settings, such as `evidence_type`.
- It is written as an inline table or uses multi-line strings.

Before showing the plan, vt loads the new configuration and compares every profile
with the old one. Any other difference stops the migration. After writing, it loads
the file again and restores the previous one if that fails.

## Evidence and approvals

Evidence belongs to one commit, so commit the migration and verify the new commit as
after any other change. Approvals from before are rejected: preview the checks again.

| Check | Comparison with a base before the migration |
| --- | --- |
| Same plan | `vt diff`, `vt gate` and reports use the evidence of the base as before. |
| Changed argument (`--change-arguments`) | The base shows no evidence for the check, because it was recorded with another command. A [regression gate](../quality-gates.md) can stay incomplete until the base is a commit after the migration. |

In both cases [vt history](history.md) keeps every earlier result under the same profile name.

## Exit codes

0 on success, also when there is nothing to migrate. 1 on error.

## Common errors

`approval does not match` means that the configuration or the options changed since
the preview. `was restored` means that the new file could not be loaded and the
previous one is back in place.

## Related commands

[vt profiles discover](profiles-discover.md) · [vt verify](verify.md) · [vt history](history.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
