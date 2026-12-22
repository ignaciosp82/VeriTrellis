## Decisions

- **The server never runs checks.** It records a request. Approval in an MCP prompt was rejected: clients can answer prompts without a person, and evidence recorded in the environment of the server process could look outdated in the person's terminal.
- **Two bindings.** The request stores the commit and the portable fingerprint of each operation, computed from the declared profile, so asking starts no executable or Docker command. The approval digest covers the request ID and the full plans resolved by the person, which include the root, executable and environment.
- **Claim before running.** An update from `PENDING` to `STARTED` decides which approval wins. A crash leaves `STARTED`, which cannot run again. Repeating a check needs a new request, never an old approval.
- **Stale is computed.** A pending request for another commit reads as `STALE`. No background job rewrites it.
- **Same runner.** An approved request uses the shared runs of `vt verify --all`, so evidence and execution policy are the same.
- **Agent text is untrusted.** The reason and client name are bounded and printed quoted.
- **Bounded queue.** Repeating a pending selection returns the same request, and 50 can be pending per commit.

## Risks

- An agent with a shell can run `vt requests --approve`, as it can run `vt verify --approve` today. The skill forbids it, and the documentation says that only the agent's own permissions prevent it.
