# Proposal

## Why

A comparison with OpenSpec 2.4.2 found documents that OpenSpec validates and vt read only in part. With `#### scenario: Two` or a tab after the hashes, vt left the scenario out without a warning, so the requirement could be `VERIFIED` without it. Spec Kit documents had the same gap: functional requirements under extra headings, or with an ID such as `FR-001a`, were left out.

## What Changes

- Headings accept any letter case, any space after the hashes and closing hashes.
- A `####` heading inside a requirement is a scenario even without the `Scenario:` label. A `###` heading of the Requirements section with scenarios is a requirement.
- Spec Kit items are read under any heading of the Requirements section, with a letter after the number, and with a dash instead of a colon.
- A label without a name is an import conflict instead of being ignored.

## Capabilities

### New Capabilities

### Modified Capabilities

- `requirements-import` reads the same OpenSpec headings as OpenSpec, and more Spec Kit variants.

## Impact

The next import can add criteria that were missing. They stay pending until they have a test. Other importers also accept tabs and closing hashes.
