#!/usr/bin/env bash
# Register the Vue + FloMorphic flow sample and print the embed URL.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BASE="${APP_GATEWAY_URL:-http://127.0.0.1:8095}"
APP_JSON="$ROOT/samples/vue-dq-completeness/app.json"

echo "→ health: $BASE/healthz"
curl -sfS "$BASE/healthz" >/dev/null

echo "→ POST $BASE/api/apps"
RESP="$(curl -sfS -X POST "$BASE/api/apps" \
  -H 'Content-Type: application/json' \
  --data-binary @"$APP_JSON")"

ID="$(printf '%s' "$RESP" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')"
TITLE="$(printf '%s' "$RESP" | python3 -c 'import json,sys; print(json.load(sys.stdin)["title"])')"

echo
echo "created: $TITLE"
echo "id:      $ID"
echo "embed:   $BASE/embed/$ID"
echo
echo "Open the embed URL, click Start DQ Completeness flow, and confirm ok:true with a FloMorphic pid."
