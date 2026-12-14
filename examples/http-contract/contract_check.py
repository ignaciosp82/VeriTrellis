"""Check the pilot's HTTP response against its OpenAPI 3.1 document."""

from http.client import HTTPConnection
from http.server import ThreadingHTTPServer
import json
from pathlib import Path
import sys
from threading import Thread

VIOLATION_PREFIX = "GET /health violates its OpenAPI contract: "


class ContractViolation(Exception):
    pass


def check_health():
    from jsonschema import Draft202012Validator, ValidationError

    from service import HealthHandler

    document = json.loads(Path(__file__).with_name("openapi.json").read_text(encoding="utf-8"))
    responses = document["paths"]["/health"]["get"]["responses"]
    schema = responses["200"]["content"]["application/json"]["schema"]
    Draft202012Validator.check_schema(schema)
    with ThreadingHTTPServer(("127.0.0.1", 0), HealthHandler) as server:
        thread = Thread(target=server.serve_forever)
        thread.start()
        connection = HTTPConnection("127.0.0.1", server.server_port, timeout=5)
        try:
            connection.request("GET", "/health")
            response = connection.getresponse()
            if response.status != 200:
                raise ContractViolation(f"expected HTTP 200, received {response.status}")
            if response.getheader("Content-Type", "").split(";", 1)[0].strip().lower() != "application/json":
                raise ContractViolation("expected Content-Type application/json")
            try:
                payload = json.loads(response.read())
            except (UnicodeDecodeError, json.JSONDecodeError) as error:
                raise ContractViolation(f"invalid JSON response: {error}") from error
            try:
                Draft202012Validator(schema).validate(payload)
            except ValidationError as error:
                raise ContractViolation(error.message) from error
        finally:
            connection.close()
            server.shutdown()
            thread.join()


if __name__ == "__main__":
    try:
        check_health()
    except ContractViolation as error:
        print(VIOLATION_PREFIX + str(error), file=sys.stderr)
        raise SystemExit(1) from None
    except Exception as error:
        print(f"GET /health check could not run: {type(error).__name__}: {error}", file=sys.stderr)
        raise SystemExit(2) from None
    print("GET /health matches its OpenAPI response contract")
