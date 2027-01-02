## Why
The JavaScript helper blocks its own verification when CI supplies no output directory. Running a baseline also detaches the original branch.
## What Changes
Run the pinned CI helper in a temporary local clone of the committed revision. Choose a fresh local report directory in per-worktree Git metadata.
## Impact
The downstream template and CI-010-01 pilot. Keep the provider templates and their recorded input fingerprints unchanged.
