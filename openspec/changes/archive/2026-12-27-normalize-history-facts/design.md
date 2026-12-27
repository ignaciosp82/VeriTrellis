## Context

A run selects checks from one immutable import. An import can exist without a run. Replaying a definition must never move a historical record to another revision.

## Decisions

1. Index membership by logical requirement and criterion. Reject competing parent versions. Use content fingerprints for reusable definitions and caller-supplied import IDs for separate events. Preserve the current pointer on replay.
2. Keep process duration once per launch. Attribute only observed cases to exact selection tuples. Absent case durations remain unknown.
3. Link mappings to criterion versions and reusable profiles. Store local, portable and strict execution fingerprints separately. Require equal revision for freshness. Bind manual reviews to the original manual mapping.

## Risks

The graph assumes single-owner updates and trusted resolved input. No remote decoding, persistence, execution changes, authorization, automatic migration or trend UI. Avoid storing secrets in definition payloads.
