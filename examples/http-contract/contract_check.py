"""Check the pilot's HTTP response against its OpenAPI 3.1 document."""

from http.client import HTTPConnection
from http.server import ThreadingHTTPServer
import json
from pathlib import Path
import sys
from threading import Thread

from jsonschema import Draft202012Validator, ValidationError

from service import HealthHandler


def check_health():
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
                raise ValueError(f"expected HTTP 200, received {response.status}")
            if response.getheader("Content-Type", "").split(";", 1)[0].strip().lower() != "application/json":
                raise ValueError("expected Content-Type application/json")
            Draft202012Validator(schema).validate(json.loads(response.read()))
        finally:
            connection.close()
            server.shutdown()
            thread.join()


if __name__ == "__main__":
    try:
        check_health()
    except (ValueError, ValidationError) as error:
        detail = error.message if isinstance(error, ValidationError) else str(error)
        print(f"GET /health violates its OpenAPI contract: {detail}", file=sys.stderr)
        raise SystemExit(1) from None
    print("GET /health matches its OpenAPI response contract")
