## Decisions

- Keep HTTP and OpenAPI validation in the pilot test command. VeriTrellis uses the existing generic runner, approval flow, and evidence model.
- Bind the example service to an ephemeral loopback port and validate a real HTTP response. Use a Draft 2020-12 validator for the inline response schema in the OpenAPI 3.1 description.
- Preserve the contract, test and mappings across the two Git revisions. The failing revision changes only the service implementation to omit `version`.
