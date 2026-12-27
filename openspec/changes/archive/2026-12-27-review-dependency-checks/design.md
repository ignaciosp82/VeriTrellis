## Context

The public database can change or become unavailable. Successful fixture checks cannot replace live verification.

## Goals / Non-Goals

Exercise the distinction between clean, called vulnerability and unavailable database independently of live advisory availability. Keep new analyzers and adapters out of scope.

## Decisions

Reuse the pinned govulncheck and the existing normalized report. Verify module contents before running the fixtures with Go proxy downloads disabled. Require the exact known finding and a specific scanner error for the absent database. Fail unexpected tool errors even if a fixture expects a finding.

## Risks / Trade-offs

The extra workflow consumes runner time. Limit it to changes to dependency inputs and the checks themselves. Keep existing CI and its live module scan on all pull requests.
