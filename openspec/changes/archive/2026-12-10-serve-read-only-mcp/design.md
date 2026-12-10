## Decisions

- Use the official Go MCP SDK. Bind each server to one project directory supplied by the launcher.
- Use strict typed inputs and structured outputs. Reuse CLI queries and Git impact links.
- Open SQLite in read-only mode for queries. Omit test execution and write tools. Do not query the Docker daemon from MCP. Present stored Docker results as historical until freshness can be checked by the CLI.
