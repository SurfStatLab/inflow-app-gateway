# Sample: Leave request

End-to-end check that the App Gateway can register an app, serve the embed
shell, mount a custom JS renderer, and invoke an `http` action.

## Prerequisites

Gateway running locally:

```bash
go run ./cmd/api
# → http://127.0.0.1:8095
```

## Register + open

```bash
./samples/leave-request/register.sh
```

The script prints the minted app id and the embed URL. Open that URL in a
browser, fill Days / Reason, click **Submit (http echo)** — the status panel
should show `ok: true` with the httpbin echo payload.

## Manual curl

```bash
curl -sS -X POST http://127.0.0.1:8095/api/apps \
  -H 'Content-Type: application/json' \
  -d @samples/leave-request/app.json
```
