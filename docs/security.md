# Security

The MCP server (`vt mcp serve`) only reads the configured project. It opens
the database read-only, makes no network requests, and starts no process other
than read-only `git` commands that identify the current revision. It runs over
stdio for one local user, so it has no authentication or rate limiting. See the
[privacy policy](../PRIVACY.md).

Scanners may report `github.com` URLs or process launches in this repository.
They come from release, CI and pilot scripts under `scripts/` and `examples/`,
and from the verification runner, not from the MCP server.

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

Evidence bundles are signed with Ed25519. `vt evidence import` trusts only the
public keys listed under `evidence.trust.keys` in the committed configuration
and the project's own `project.id`. A digest alone never grants trust. Import
accepts exactly three regular ZIP entries with fixed names and bounded sizes,
so paths such as `../` or links are rejected. It verifies the signature and
digests, the commit and every criterion before one transaction writes the
records, and it never runs commands. Bundles contain no commands, paths,
environment variables or logs. Keep private keys in CI secrets; anyone holding
one can sign evidence that a project trusting it will accept.
