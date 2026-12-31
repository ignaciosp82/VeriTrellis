# vt evidence import

Validate a signed evidence bundle and record it in this workspace.

## Usage

```text
vt evidence import [--dry-run] <bundle>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `<bundle>` | ZIP file created by [vt evidence export](evidence-export.md). |
| `--dry-run` | Validate the bundle and count new records without writing them. |

## Prerequisites

Initialize the workspace, fetch the bundle's commit and apply the requirements import. The committed `veritrellis.toml` must have the same `project.id` as the exporter and list the signer's public key under [`evidence.trust.keys`](../configuration.md#evidence-portability). Preview and import reject local changes to the project ID, trusted keys or effective matching mode. Commit intended policy changes first.

Keep downloaded bundles outside the worktree so that untracked files do not affect the current verification context.

## Examples

```sh
vt evidence import --dry-run ../run.zip
vt evidence import ../run.zip
```

## Example output

```text
Commit: 3f5d8c1e9a7b2c4d6e8f0a1b3c5d7e9f1a2b4c6d
Signer: ci
Bundle: sha256:6b1f...
Imported automated evidence: 12
Imported manual reviews: 1
Already present: 0
```

Import never runs commands. It checks the whole bundle first and then writes every record in one transaction, so a rejected bundle changes nothing. Exact duplicates are counted and skipped. A reused identifier with different content rejects the entire bundle. Imported records keep the time they were recorded, so a bundle imported after a newer local run does not override it: status, reports and history all let the most recently recorded outcome decide.

[vt status](status.md), [vt report](report.md), [vt gate](gate.md) and [vt badges](badges.md) count imported automated evidence only when its context matches this workspace under `evidence.trust.match`. Imported manual reviews count when the criterion and its manual mapping are unchanged. Other imported evidence remains in [vt history](history.md), marked `imported from <signer>@<bundle>`.

## Exit codes

0 when the bundle is valid, including a dry run. 1 when the bundle is rejected or on error.

## Common errors

| Message | Action |
| --- | --- |
| `REJECTED: the signer ... is not listed` | Add the exporter's public key to `evidence.trust.keys` through a reviewed commit. |
| `REJECTED: the bundle belongs to project ...` | Import the bundle into the project that exported it. |
| `REJECTED: commit ... is not present` | Fetch the commit, for example with a deeper clone. |
| `REJECTED: ... does not match the signed digest` | The bundle was altered. Export it again. |
| `REJECTED: unexpected bundle entry` | The archive contains other files or unsafe paths. Use the exported file unchanged. |
| `REJECTED: criterion ... is not imported here` | Run `vt requirements import --apply` on the bundle's commit. |

## Related commands

[vt evidence export](evidence-export.md) · [vt history](history.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
