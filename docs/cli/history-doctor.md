# vt history doctor

Inspect the local history provider and compare the workspace evidence policy with Git HEAD. Run from an initialized workspace with schema 13 or later. This command opens SQLite read-only and does not migrate or repair data.

## Usage

```text
vt history doctor --security [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--security` | Required. Report security observations and provider limits. |
| `--format` | Optional. Use text (default) or json. |

## Examples

```sh
vt history doctor --security
vt history doctor --security --format json
```

## Example output

Excerpt from an empty workspace.

```text
History provider: sqlite
snapshot_read: passed
run_headers: unknown
```

JSON contains `provider` and an array of `controls` with `name` and `status`.

| Control | Interpretation |
| --- | --- |
| `snapshot_read` | A read transaction completed. |
| `run_headers` | Header checks passed for the project's runs. Empty history is unknown. This does not inspect every fact or verify signatures. |
| `committed_policy_match` | Compares project ID, effective context mode and trusted bundle keys against HEAD. A difference is failed. Unavailable Git data or unreadable committed configuration is unknown. |
| `bundle_trust` | Configured means a project ID and public keys are present. It provides no assurance about key ownership or current authority. |
| `filesystem_permissions`, `key_protection` | Unknown. Review OS permissions and the signing environment separately. |
| `remote_transport`, `provider_authorization`, `signed_history`, `rollback_detection`, `provider_audit` | Unsupported by local SQLite. Bundle signatures are separate. |

## Exit codes

0 means the report was produced, including when a check failed. Inspect individual statuses before relying on any control. Only `passed` confirms the specific observation. 1 indicates an invalid invocation or unreadable configuration, schema or history. Check access and database integrity before retrying. Never infer a pass from missing output.

## Related commands

[vt history status](history-status.md) · [Audit decisions](../history-threat-model.md#audit-decisions)
