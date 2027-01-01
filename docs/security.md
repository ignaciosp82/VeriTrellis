# Security

By default the MCP server (`vt mcp serve`) only reads the configured project. It
opens the database read-only, makes no network requests, and starts no process other
than read-only `git` commands that identify the current revision. It runs over
stdio for one local user, so it has no authentication or rate limiting. See the
[privacy policy](../PRIVACY.md).

Three separate settings under `[mcp]` let agents record requests: verification
runs, test links and drafts of manual reviews. The server only writes the request.
It never runs a check, edits a file or records evidence. A person reviews the exact
plans, diff or observations with `vt requests` and approves a digest bound to the
request, its commit and that content. For a run, the digest also covers the profile,
command, executable and environment. Each approval works once, and a request for
another commit is refused. A manual review needs the name of the person who
confirms it. The reason, observations and client name come from the agent, so vt
shows them quoted, without control sequences. Requests separate asking from
approving for agents that only have MCP. An agent with a shell can run `vt`
itself, so restrict that in the agent's own permissions.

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

vt runs Git without the user's configuration, which can start programs. It
only keeps `safe.directory`, `core.excludesFile`, `core.autocrlf` and
`core.eol`, so that it reports the same changes as `git status`.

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
records, and it never runs commands. Treat signed ZIPs as private. Selectors, review text and
scanner findings can include paths, personal data and vulnerability details.
See [history disclosure](history-threat-model.md#history-disclosure). Keep private keys in CI secrets; anyone holding
one can sign evidence that a project trusting it will accept.

## Credential handling

Use a protected signing job and inject the private key into a dedicated environment variable only for export. Pass the variable name to `--key-env`. Never put its value in command arguments, configuration, review text or a tracked file. Generate keys outside the repository. The shell, process list and CI logs may retain arguments before vt starts. If a value was exposed, rotate it and review trust in earlier bundles.

Git settings discovery uses the verification environment plus configuration file selectors (`XDG_CONFIG_HOME`, `GIT_CONFIG_GLOBAL`, `GIT_CONFIG_SYSTEM` and `GIT_CONFIG_NOSYSTEM`). It drops ambient Git tracing and command-injected settings. Put required safe-directory settings in trusted Git configuration files. Windows process cleanup also uses the restricted verification environment. Environment filtering cannot isolate a compromised host or stop programs reading files accessible to the same user.

Shared history providers must resolve protected references through their native credential chain in a trusted adapter. Prefer short-lived, project-scoped workload identities. Keep tokens out of argv, tracked files, logs, JSON, evidence and exports. On missing, expired or rejected credentials, stop before publication, return a fixed diagnostic without raw provider errors and renew authorization before retrying. Never fall back to another identity or the source remote. No remote credential chain is shipped yet. Local Ed25519 signing uses an environment variable and requires explicit key rotation.
