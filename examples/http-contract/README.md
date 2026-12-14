# HTTP contract pilot

This example tests a real `GET /health` request against the inline response schema in [`openapi.json`](openapi.json). The service listens on an ephemeral loopback port and the test stops it after each run. The test checks HTTP 200 and `application/json`, then validates the body using JSON Schema Draft 2020-12. [OpenAPI 3.1 schema dialect](https://spec.openapis.org/oas/3.1/dialect/2024-11-10.html)

OpenSpec scenario `HTTP-001-01` maps to the `health-response-contract` selector. The `http-contract` profile runs the test through the existing approved generic runner.

## Verify two revisions

Copy this directory into its own Git repository. Install the dependencies in a Python environment outside the checkout and put its `python` on `PATH`. If using `venv`, create it with `python -m venv --copies` so `vt` resolves the interpreter inside that environment. Commit the example files before running verification.

```sh
python -m pip install -r requirements.txt
vt init
vt requirements import --apply
vt verify --all --dry-run --format json
vt verify --all --approve DIGEST_FROM_PREVIEW
```

Record the passing commit as `BASE_SHA`. Remove only the `version` entry from the object returned by `health()` in `service.py` and commit the change. Repeat the preview and approval with the new digest. The test exits unsuccessfully with `'version' is a required property`. Keep the same checkout and database so both revisions' evidence remains available.

```sh
vt history HTTP-001
vt report --base BASE_SHA --format json
vt report --base BASE_SHA --format html
```

The evolution section shows `REGRESSION` for `HTTP-001-01`. The HTML report links the passing base and failing proposed evidence records.
