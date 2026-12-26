## Why

An indented example once hid a scenario, so passing the first check could satisfy a 100% gate (#216). [#221](https://github.com/ignaciosp82/VeriTrellis/issues/221) covers that risk from import through the gate.

## What Changes

Exercise CLI status, JSON reporting and gate decisions before and after the second scenario passes. Repeat both observations after applying the unchanged import.

## Capabilities

Existing scenarios IMP-016-07, EVD-006-01 and GAT-001-03 specify this behavior.

## Impact

Go tests and the self-verification mapping for mixed evidence.
