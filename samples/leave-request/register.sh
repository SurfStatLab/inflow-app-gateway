#!/usr/bin/env bash
# Register the leave-request sample and print the embed URL.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BASE="${APP_GATEWAY_URL:-http://127.0.0.1:8095}"
APP_JSON="$ROOT/samples/leave-request/app.json"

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
echo "front:   $BASE/a/leave-request/"
echo "submit:  $BASE/a/leave-request/submit"
echo
echo "Open the front URL and submit the form."
