# Proposal

## Why

Runs of real tools found reports that vt misread. GoogleTest and CTest mark disabled tests only with an attribute, and jest-junit writes a `test.todo` like a passing case. All of them counted as `PASSED`. OSV-Scanner lists Go, Python and Rust advisories next to their GitHub alias, and vt answered `ERROR` because only the alias has a severity.

## What Changes

- Attributes such as `status="disabled"` skip a JUnit XML case.
- A suite that lists more cases than it counts gives no credit to its cases that took no time.
- An OSV advisory without a GitHub severity takes the one of its alias in the report.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` recognizes tests that did not run.
- `dependency-security` reads the severity of aliases.

## Impact

A fast Jest test in a file with a `test.todo` can change from `PASSED` to `ERROR`. The documentation says how to avoid it.
