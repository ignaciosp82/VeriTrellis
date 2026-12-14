"""HTTP service used by the contract pilot."""

from http.server import BaseHTTPRequestHandler
import json


def health():
    return {"status": "ok", "version": "1.0.0"}


class HealthHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != "/health":
            self.send_error(404)
            return
        body = json.dumps(health()).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
