# vt suggest

Suggest existing tests for criteria without tests, and record your decision on each one.

## Usage

```text
vt suggest [--requirement <id>] [--criterion <id>] [--limit <n>] [--format text|json]
vt suggest --requirement <id> --criterion <id> --selector <selector> [--approve <digest> | --dismiss] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--requirement` | Only this requirement. |
| `--criterion` | Only this criterion of the requirement. |
| `--limit` | Suggestions per criterion, from 1 to 50. Defaults to 3. |
| `--selector` | Review one suggested test: its source, the diff of the mapping file and an approval digest. |
| `--approve` | Link the test with the digest from its review. |
| `--dismiss` | Record that the test does not verify the criterion. |
| `--format` | `text` (default) or `json`. |

## Prerequisites

Import the requirements and configure a [mapping file](../test-mappings.md). The worktree can have uncommitted changes.

## Examples

```sh
vt suggest
vt suggest --requirement ORD-001 --criterion ORD-001-03 --selector tests/test_orders.py::test_cancelled_order_is_refunded
```

## Example output

```text
ORD-001 / ORD-001-03 Refund a cancelled order
   42% tests/test_orders.py::test_cancelled_order_is_refunded (no profile)
       name shares cancelled, order, refund; source shares amount
Criteria without tests: 1, with suggestions: 1
```

The local provider looks at the selectors of configured profiles, the Go tests and
the pytest functions and methods of the worktree. It compares the words of each criterion with
the name and source of every test. Rare words count more, and words in the name
count more than in the source. A test that contains the criterion ID scores 100%.
The same project always gives the same list. vt runs no test and sends nothing
outside your machine.

The percentage says how many of the words match. It does not say that the test
verifies the criterion, so read the test before approving. Approving writes the
shown diff to the mapping file and nothing else: commit it, add a
[profile](../configuration.md#profiles) if the test has none, and run
[vt verify](verify.md). Only that run is evidence.

A dismissed test is not suggested again until the text of the criterion changes.
To link it after all, edit the mapping file.
`vt requests --all` lists every decision.

## Exit codes

0 on success, also when nothing matches. 1 on error.

## Common errors

`is not a current suggestion` means that the test does not match, was dismissed or
no longer exists. Link other tests by hand. `approval does not match` means that the mapping
file, the commit or the criterion changed since the review.

## Related commands

[vt requirement](requirement.md) · [vt requests](requests.md) · [vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
