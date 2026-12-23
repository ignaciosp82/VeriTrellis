## Why

Ship mutation reports, test suggestions and agent requests that a person approves in v0.10.0.

## What Changes

Review main twice, fix what the reviews find and validate the official candidate against v0.9.0. Exercise the JavaScript regression and recovery before promoting the same commit. Update the downstream pins, receipts and release documentation, and move the downstream template to actions that run on Node 24 ([#122](https://github.com/ignaciosp82/VeriTrellis/issues/122)).

## Capabilities

The existing distribution and CI scenarios apply without new requirements.

## Impact

GitHub Releases, downstream templates and recorded verification evidence. The database moves to schema 12, which earlier versions refuse. v0.9.0 rejects evidence bundles that contain a mutation report.
