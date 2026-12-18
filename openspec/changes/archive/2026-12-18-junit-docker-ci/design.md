## Context

`runCommand` replaces `{report_dir}` with a fresh local directory, but `runDocker` sent `plan.Command` unchanged. The container bootstrap creates `/tmp/vt-junit` on the `/tmp` tmpfs and exports `VT_JUNIT_REPORT_DIR`, so only commands that read the variable worked.

## Decisions

- **Resolve the placeholder when the container command is built.** `dockerCommand` substitutes `/tmp/vt-junit`. The approval hash and the stored command keep `{report_dir}`, like local runs.
- **Use the pinned Python image and the standard library.** The check writes its own JUnit XML, so the job needs no test framework in the image and no new image pull.
- **Docker-only mapping file.** `examples/isolation/test-mappings.yaml` maps the container case to EXE-008-04 only in the Docker scenario. The main self-verification already replays that scenario through `isolation-replay`, so it fails too if the JUnit container check fails, without a second replay profile.
- **Two failure paths for the acceptance.** A missing report directory gives no report and `ERROR`. A report directory inside the worktree gives a `<failure>` and `FAILED`. The host also compares the worktree's XML files before and after the run.

## Risks

- The check depends on the bootstrap's report path. That is intended: a change to the path must keep it outside the worktree.
