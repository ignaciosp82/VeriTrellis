# vt requirements import

Preview or apply requirement and criterion changes.

## Usage

```text
vt requirements import [--apply]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--apply` | Optional. Persist the reviewed import in SQLite. |

## Prerequisites

Initialize the project and review the discovered sources. Preview the changes again after any source edit.

## OpenSpec headings

Since v0.11.0, a fourth-level heading inside an OpenSpec requirement can
introduce a scenario even without the `Scenario:` label. For example,
`#### Notes` counts as a scenario. Use a paragraph for explanatory notes.
Review the preview after upgrading because newly discovered criteria need
their own mappings. A scenario label without a name raises a conflict.

## Nested OpenSpec sections

Starting with v0.11.1, a `### Requirements` section can contain a `#### Requirement:` heading and `##### Scenario:` headings. A sibling `### Notes` section ends the import scope. The document title `# Requirements` alone does not open a section.

If an earlier version skipped a nested section, preview the import again. Check the restored IDs and resolve any duplicate headings before applying. Run `vt status` afterwards to see which scenarios still need evidence.

## Removed requirements and criteria

Each import covers the full configured source set. Check the preview for `retire` and `retire-criteria`, especially after changing discovery patterns. Applying an empty scan retires all active entries. A failed scan or an import conflict leaves the previous set intact.

Retired entries leave current coverage and verification plans. Their evidence remains available through [vt history](history.md). Reimporting the same source and keys restores their identities. Earlier evidence keeps its original revision.

## Moved requirements

When an ID leaves its file and appears in another one, the preview shows `move` with the previous source. The requirement keeps its criteria and evidence. If both files contain the ID, the import reports a conflict. A requirement without an ID is retired and added again.

## Examples

```sh
vt requirements import
vt requirements import --apply
```

## Example output

```text
Requirements import applied.
```

## Exit codes

0 on success and 1 on error.

## Common errors

Resolve duplicate IDs and incompatible formats at the source, then preview again.

## Related commands

[vt requirement](requirement.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
