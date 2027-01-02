# vt evidence export

Write a signed bundle with the evidence recorded for one commit. This includes evidence for requirements and criteria retired in later revisions. Export fails before writing the destination if any uncompressed entry exceeds 32 MiB or the ZIP exceeds 64 MiB.

## Usage

```text
vt evidence export --output <file> [--revision <revision>] [--key-env <name>]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--output` | Required new ZIP file. Existing files are never overwritten. |
| `--revision` | Commit whose evidence is exported. Defaults to `HEAD`. |
| `--key-env` | Name of the environment variable holding the signing key. Use ASCII letters, digits and underscores, starting with a letter or underscore. Omit the option for `VT_EVIDENCE_SIGNING_KEY`. An empty name is invalid. |

## Prerequisites

Set a stable `id` in the `[project]` table of `veritrellis.toml` and commit it. `vt init` adds one to new configurations. Create a signing key with [vt evidence keygen](evidence-keygen.md), keep the private key as a CI secret and list the public key under [`evidence.trust.keys`](../configuration.md#evidence-portability).

## Examples

```sh
VT_EVIDENCE_SIGNING_KEY="$(cat ../ci.key)" vt evidence export --revision HEAD --output ../run.zip
```

## Example output

```text
Bundle: ../run.zip
Commit: 3f5d8c1e9a7b2c4d6e8f0a1b3c5d7e9f1a2b4c6d
Signer: ed25519:9Lr0...
Automated evidence: 12
Manual reviews: 1
```

The bundle contains `manifest.json`, `manifest.sig` and `evidence.json`. The manifest names the project, the commit, SHA-256 fingerprints of the configuration and mapping files as committed at that commit, and the digest of `evidence.json`. Each record keeps its stable ID, outcome, timestamp, classification and two context fingerprints used by [vt evidence import](evidence-import.md). The exporter does not collect raw console logs or environment dumps. Treat the signed ZIP as private. Selectors, review authors and descriptions, scan findings and mutation reports may reveal paths, personal information or vulnerability details. Review the contents before sharing with authorized recipients. Signing provides no encryption.

Evidence recorded by older releases has no context fingerprint. It is described only when it is still current in this clean workspace, and is otherwise exported as historical. Imported evidence and criteria without stable IDs are skipped.

## Exit codes

0 when the bundle is written. 1 on error, including a commit without exportable evidence.

## Common errors

Use a dedicated variable name beginning with an ASCII letter or underscore, followed by letters, digits or underscores. An empty name, unset variable or malformed key stops export. Pass only the name, never the secret. See [credential handling](../security.md#credential-handling).

If the project has no `id`, copy the suggested line into `veritrellis.toml` and commit it. If the key is rejected, create it again with `vt evidence keygen`.

## Related commands

[vt evidence import](evidence-import.md) · [vt evidence keygen](evidence-keygen.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
