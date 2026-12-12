## Decisions

- Build with the Go version from go.mod, CGO disabled and trimmed paths. Use ZIP for Windows and tar.gz for Unix.
- Verify every asset with SHA-256. Test the packaged executable on the matching runner, including a real project import and an MCP query.
- Publish only version tags after all package jobs succeed. Upload the complete set to a draft before publishing.
