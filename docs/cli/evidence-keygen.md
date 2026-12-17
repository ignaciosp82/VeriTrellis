# vt evidence keygen

Create an Ed25519 key pair for signing evidence bundles.

## Usage

```text
vt evidence keygen --output <file>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--output` | Required new file for the private key, created with owner-only permissions. |

## Prerequisites

Run it outside the repository or in an ignored location so the private key is never committed.

## Examples

```sh
vt evidence keygen --output ci.key
```

## Example output

```text
Private key: ci.key (store it as a CI secret and never commit it)
Add the public key to veritrellis.toml:

[evidence.trust.keys]
signer = "ed25519:9Lr0..."
```

Store the file content as a CI secret, for example `VT_EVIDENCE_SIGNING_KEY`, and delete the local copy. Rename `signer` to a name that identifies the source, such as `ci`. That name appears on imported evidence.

## Exit codes

0 when the key is written. 1 on error, including an existing output file.

## Common errors

If the file exists, choose another name. To rotate a key, add the new public key, move the secret and remove the old entry once its bundles are no longer imported.

## Related commands

[vt evidence export](evidence-export.md) · [vt evidence import](evidence-import.md) · [Command index](README.md)
