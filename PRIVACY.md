# Privacy policy

VeriTrellis (`vt`), including its MCP server (`vt mcp serve`), runs entirely
on your computer.

## Data collection

VeriTrellis collects no personal data, usage data or telemetry. It has no
accounts, sends no analytics and contacts no VeriTrellis service.

## Data the tool reads and stores

- It reads the requirement specifications, test mappings and configuration in
  the project you point it at.
- It stores verification evidence in a local SQLite database inside that
  project (`.veritrellis/state.db` by default).
- `vt suggest` reads your test sources to compare them with the criteria. The
  comparison runs on your computer.
- The MCP server returns results only to the MCP client that started it, over
  standard input and output. It opens that database read-only, unless you let
  agents record requests. A request stores the reason, the client name and any
  test selectors or review text that the agent sent.

## Network access

The MCP server makes no network requests. The CLI makes none either, unless
you configure a verification profile that runs your own tests with network
access. Those tests run under your control and your own policies.

## Sharing

VeriTrellis shares no data with anyone. Reports and badges are files you
generate and choose where to publish. The MCP client or AI assistant you
connect to the server has its own privacy policy, which governs what it does
with the results.

## Contact

Open an issue at https://github.com/ignaciosp82/VeriTrellis/issues.
