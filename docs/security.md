# Security

Initialization reads discovery metadata and writes local VeriTrellis state.
It does not load test frameworks or run project-defined commands. Existing
configuration is preserved. The initializer rejects symbolic links and
Windows reparse points at its configuration and storage locations.

Verification requires a clean Git worktree and explicit approval of the
execution plan shown by `vt verify --dry-run`. Trusted local execution
requires `execution_mode = "local"` and `allow_network = true`.

The runner invokes an executable with structured arguments, filters the
environment and stops the launched process at its timeout. It discards raw
logs and keeps only bounded structured events in memory when parsing Go test
results. Local execution shares the caller's permissions. Filesystem, network,
and process-tree containment require Docker execution.

Docker mode requires an offline policy and a pinned local Linux image. The
container receives a bounded Git archive on stdin and extracts it to a
temporary filesystem. It receives no host bind mounts or inherited test
environment. It runs without a network, with a read-only root filesystem,
an unprivileged user, no extra capabilities and CPU, memory and PID limits.
On interruption or timeout the verifier requests forced removal and reports
an error if it cannot confirm removal.
