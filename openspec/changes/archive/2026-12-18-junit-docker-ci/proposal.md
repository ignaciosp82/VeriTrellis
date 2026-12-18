## Why

The Docker bootstrap for `junit-xml` was only tested under `/bin/sh` on the host, and the `docker-isolation` CI job covered just the isolation boundary. Running a real profile in the container showed that `{report_dir}` was passed to the command literally in Docker mode, so every Docker `junit-xml` check ended in `ERROR`. Tracked in #40.

## What Changes

- Resolve `{report_dir}` to `/tmp/vt-junit` in Docker commands. The approved plan still shows the placeholder.
- Add a `docker-junit` profile to `scripts/self_verify.py --docker`. Its check (`examples/isolation/junit_check.py`) writes a JUnit report from inside the container and fails when the report directory is inside the worktree, already holds a report or disagrees with `VT_JUNIT_REPORT_DIR`. Without the directory no report is written and the check ends in `ERROR`.
- After the run the helper fails if any XML report appeared in the host worktree.

## Impact

- Code: `internal/project/docker.go`, `scripts/self_verify.py`, `examples/isolation/`.
- Spec: EXE-008-04 now describes a real container run.
- CI: one more short container run in `docker-isolation` and in the `isolation-replay` check of the main job. No new job.
