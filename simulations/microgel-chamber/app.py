"""Launch the local microgel chamber with Python's standard library."""

import argparse
import hashlib
import json
import webbrowser
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from model import DEFAULTS, PROFILES, STEPS, TARGET, chamber
from observation import DEFAULTS as INSTRUMENT
from observation import DATA, observe

ROOT = Path(__file__).resolve().parent
PHYSICS = {**DEFAULTS, "cooperativity": 4}
PARAMS = {**PHYSICS, **INSTRUMENT}
CHECK = ROOT / "accuracy.json"
SIZE_CHECK = json.loads(CHECK.read_text(encoding="utf-8"))["size"]
HASHES = {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in (ROOT/"model.py", ROOT/"observation.py", DATA, CHECK)}
ASSETS = {"/": ("index.html", "text/html"), "/style.css": ("style.css", "text/css"),
          "/view.js": ("view.js", "text/javascript")}


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        url = urlsplit(self.path)
        if url.path in ASSETS:
            path, mime = ASSETS[url.path]
            body = (ROOT / path).read_bytes()
        elif url.path == "/run":
            try:
                query = parse_qs(url.query, strict_parsing=True, keep_blank_values=True, max_num_fields=len(PARAMS))
                if query.keys() - PARAMS.keys() or any(len(v) != 1 for v in query.values()):
                    raise ValueError("unexpected or repeated input")
                params = {k: type(v)(query[k][0]) if k in query else v for k, v in PHYSICS.items()}
                instrument = {k: type(v)(query[k][0]) if k in query else v for k, v in INSTRUMENT.items()}
                result = chamber(**params, record=True)
                result["observation"] = observe(result, **instrument)
                result["observation"]["size_check"] = dict(mae_um=SIZE_CHECK["mae_um"], worst=SIZE_CHECK["worst"])
                result.update(inputs=params, profiles=PROFILES, steps=STEPS, target=TARGET,
                              model_sha256=HASHES["model.py"], source_sha256=HASHES)
                body = json.dumps(result, allow_nan=False, separators=(",", ":")).encode()
            except (ValueError, OverflowError) as error:
                self.send_error(400, explain=str(error))
                return
            mime = "application/json"
        else:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", mime + "; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        try:
            self.wfile.write(body)
        except (ConnectionResetError, BrokenPipeError):
            pass


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=0, help="local port (default: choose an available port)")
    parser.add_argument("--no-browser", action="store_true")
    args = parser.parse_args()
    with ThreadingHTTPServer(("127.0.0.1", args.port), Handler) as server:
        address = f"http://127.0.0.1:{server.server_port}/"
        print(address, flush=True)
        if not args.no_browser:
            webbrowser.open(address)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
