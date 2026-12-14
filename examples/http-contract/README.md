# HTTP contract pilot

This example tests a real `GET /health` request against the inline response schema in [`openapi.json`](openapi.json). The service listens on an ephemeral loopback port and the test stops it after each run. The test checks HTTP 200 and `application/json`, then validates the body using JSON Schema Draft 2020-12. [OpenAPI 3.1 schema dialect](https://spec.openapis.org/oas/3.1/dialect/2024-11-10.html)

OpenSpec scenario `HTTP-001-01` maps to the `health-response-contract` selector. The `http-contract` profile runs the test through the existing approved generic runner.

## Verify two revisions

Copy this directory into its own Git repository. Install the dependencies in a Python environment outside the checkout and put its `python` on `PATH`. If using `venv`, create it with `python -m venv --copies` so `vt` resolves the interpreter inside that environment. Commit the example files before running verification.

```sh
python -m pip install -r requirements.txt
vt init
vt requirements import --apply
vt verify --requirement HTTP-001 --criterion HTTP-001-01 --profile http-contract --dry-run --format json
vt verify --requirement HTTP-001 --criterion HTTP-001-01 --profile http-contract --approve DIGEST_FROM_PREVIEW
```

Record the passing commit as `BASE_SHA`. Remove only the `version` entry from the object returned by `health()` in `service.py` and commit the change. Repeat the preview and approval with the new digest. The test exits unsuccessfully with `'version' is a required property`. Keep the same checkout and database so both revisions' evidence remains available.

```sh
vt history HTTP-001
vt report --base BASE_SHA --format json
vt report --base BASE_SHA --format html
```

The evolution section shows `REGRESSION` for `HTTP-001-01`. The HTML report links the passing base and failing proposed evidence records.

## Mutation pilot

From the conforming revision, run `python -B mutation_pilot.py` to print the JSON mutation report. The pilot runs the unchanged OpenAPI check in a fresh temporary copy for each case.

| Mutation | Expected result |
|---|---|
| Remove `version` | `KILLED` because the response violates the contract. |
| Change `version` from `1.0.0` to `2.0.0` | `SURVIVED` because the schema requires a nonempty string and does not constrain its value. |
| Raise an exception in the HTTP handler | `ERROR` because the check cannot obtain a response. |

The command exits with code 2 if the baseline fails or a mutation has an execution error, code 1 if a mutation survives without an execution error, and code 0 if all mutations are detected. This example deliberately exits 2 and still emits all three classifications. `vt` records whether the test of those expected classifications passes, while `mutation_pilot.py` emits the per-mutation details.

```sh
vt verify --requirement HTTP-002 --criterion HTTP-002-01 --profile http-mutation --dry-run
vt verify --requirement HTTP-002 --criterion HTTP-002-01 --profile http-mutation --approve DIGEST_FROM_PREVIEW
vt history HTTP-002
```
