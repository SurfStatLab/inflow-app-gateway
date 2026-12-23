#!/usr/bin/env bash
# Build dist/ and POST app manifest to a running gateway.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8095}"
FLOW_ID="${FLOW_ID:-}"
APP_SLUG="${APP_SLUG:-demo-vue}"
APP_TITLE="${APP_TITLE:-Vue SPA sample}"
FLOW_PATH="${FLOW_PATH:-run}"

if [[ -z "$FLOW_ID" ]]; then
  echo "Set FLOW_ID=flow_… (FloMorphic workflow id for the POST route)." >&2
  exit 1
fi

if [[ ! -d node_modules ]]; then
  npm install
fi
npm run build

export GATEWAY_URL APP_SLUG APP_TITLE FLOW_ID FLOW_PATH ROOT
python3 - <<'PY'
import json, mimetypes, os, pathlib, sys, urllib.request

root = pathlib.Path(os.environ["ROOT"])
dist = root / "dist"
if not dist.is_dir():
    sys.exit("dist/ missing — run vite build first")

files = {}
total = 0
for path in sorted(dist.rglob("*")):
    if not path.is_file():
        continue
    rel = path.relative_to(dist).as_posix()
    body = path.read_text(encoding="utf-8", errors="surrogateescape")
    # Skip binary for this sample — add base64 later if needed
    try:
        body.encode("utf-8")
    except UnicodeEncodeError:
        sys.exit(f"binary file not supported in sample packer: {rel}")
    total += len(body.encode("utf-8"))
    ct, _ = mimetypes.guess_type(rel)
    if rel.endswith(".html"):
        ct = "text/html; charset=utf-8"
    elif rel.endswith(".js"):
        ct = "text/javascript; charset=utf-8"
    elif rel.endswith(".css"):
        ct = "text/css; charset=utf-8"
    files[rel] = {"contentType": ct or "application/octet-stream", "body": body}

if total > 2 * 1024 * 1024:
    sys.exit(f"front files exceed 2 MiB ({total} bytes)")

doc = {
    "title": os.environ["APP_TITLE"],
    "slug": os.environ["APP_SLUG"],
    "status": "published",
    "auth": {"mode": "open"},
    "routes": [
        {
            "path": "",
            "kind": "front",
            "title": "Vue front",
            "front": {"entry": "index.html", "files": files},
        },
        {
            "path": os.environ["FLOW_PATH"],
            "kind": "flow",
            "title": "Run flow",
            "methods": ["POST"],
            "flow": {"flowId": os.environ["FLOW_ID"], "contextMode": "new"},
        },
    ],
}

url = os.environ["GATEWAY_URL"].rstrip("/") + "/api/apps"
data = json.dumps(doc).encode("utf-8")
req = urllib.request.Request(url, data=data, method="POST", headers={"Content-Type": "application/json"})
with urllib.request.urlopen(req) as resp:
    out = json.load(resp)
print(json.dumps(out, indent=2))
slug = out.get("slug") or out.get("id")
print(f"\nOpen: {os.environ['GATEWAY_URL'].rstrip('/')}/a/{slug}/")
PY