#!/usr/bin/env python3
"""24RETR-P4 Phase 1 Step 1 (Option 4): a tiny local shim translating Ollama's /api/embeddings request/
response shape to the dedicated llama-server instance's native /embedding endpoint (port 39482, launched
with -c 16384 -b 16384 -ub 16384 -- large headroom over any real corpus chunk). Lets ingestion/embed.py
(which speaks Ollama's API unmodified) point SC_OLLAMA_ENDPOINT at this shim without any product-code
change. The LIVE Ollama instance (port 11434) and its config are completely untouched -- this shim only
ever talks to the SEPARATE, dedicated llama-server process this eval stood up for itself.
"""
import http.server
import json
import urllib.request
import sys

UPSTREAM = "http://127.0.0.1:39482/embedding"
PORT = 39483


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        sys.stderr.write("shim: " + (fmt % args) + "\n")

    def do_POST(self):
        if self.path != "/api/embeddings":
            self.send_response(404)
            self.end_headers()
            return
        length = int(self.headers.get("Content-Length", 0))
        body = json.loads(self.rfile.read(length))
        prompt = body.get("prompt", "")
        req = urllib.request.Request(
            UPSTREAM,
            data=json.dumps({"content": prompt}).encode("utf-8"),
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        try:
            with urllib.request.urlopen(req, timeout=120) as resp:
                upstream_body = json.loads(resp.read().decode("utf-8"))
        except Exception as e:
            self.send_response(500)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"error": str(e)}).encode())
            return
        # llama-server's native /embedding returns [{"index":0,"embedding":[[...]]}] -- a list of one
        # object whose "embedding" field is itself a list (one row per pooling group). Ollama's API
        # returns a single flat {"embedding": [floats]}. Unwrap to match.
        vec = upstream_body[0]["embedding"]
        if vec and isinstance(vec[0], list):
            vec = vec[0]
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"embedding": vec}).encode())


if __name__ == "__main__":
    server = http.server.ThreadingHTTPServer(("127.0.0.1", PORT), Handler)
    sys.stderr.write(f"ollama-shim: listening on {PORT}, forwarding /api/embeddings -> {UPSTREAM}\n")
    server.serve_forever()
