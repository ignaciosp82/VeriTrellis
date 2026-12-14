## Decisions

- Keep mutation generation and classification in the pilot command. VeriTrellis verifies the classification through its existing generic runner and evidence store.
- Copy the same service, OpenAPI document, and contract test for the baseline and each mutation. Change only the implementation, never the tracked checkout or the contract.
- Require a passing baseline. Classify a confirmed contract violation as `KILLED`, a conforming response as `SURVIVED`, and process errors or timeouts as `ERROR`. Report diagnostics and exit with an error when the assessment is incomplete.
