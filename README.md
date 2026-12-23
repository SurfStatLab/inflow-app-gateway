# inflow-app-gateway

Standalone **App Gateway** for Inflowenger. An app is a set of short URLs:

- **Flow routes** — a path such as `/a/leave-request/submit` mapped to a
  FloMorphic flow, the same idea as a FloMorphic webhook (`/hooks/:slug`).
- **GET front routes** — HTML/JS/CSS (hosted files or a remote module URL)
  that a browser, iframe embed, or client-side app loads.

Client code does **not** fetch a list of named actions. It calls the published
URLs. Auth on those URLs is delegated to the FloMorphic webhook bound to each
flow: open (`none` + gateway IP allow-list) or required (`static`, `basic`,
`jwt`, `hmac`). The gateway does not reimplement those methods.

## Status

- `POST /api/apps` — create app
- `GET /api/apps`, `GET/PUT/DELETE /api/apps/:id`
- `GET /a/:key/` and `GET /a/:key/*` — serve the front
- `ALL /a/:key/:path` — proxy a flow route to FloMorphic `/hooks/:slug`
- `GET /embed/:id` — redirect to the front, or list the app's URLs

`:key` is the app slug when set, otherwise the minted id.

### Auth

Flow URLs inherit the app policy:

| App mode | FloMorphic webhook |
|----------|--------------------|
| `open` | `auth.method = none`, IP allow-list = gateway egress (`FLOMORPHIC_HOOK_ALLOW_IP`) |
| `required` | `static` / `basic` / `jwt` / `hmac` — the gateway forwards the credential headers |

FloMorphic JWT verification uses a shared HMAC secret or a PEM public key. It
is not JWKS. JWKS would be a later gateway addition if an IdP requires it.

The **admin** `/api/apps` CRUD is still unauthenticated. Do not expose the
gateway on a public network until that lands.

A FloMorphic flow can have only one trigger. Binding a flow that already has a
schedule fails; an existing webhook is reused and updated to the app policy.

GET front files are public so an embed or SPA can load. Mutating flow URLs
carry the app auth policy.

### Security notes

- Front file bodies are stored as text (2 MiB cap). Treat authoring as
  trusted-admin until sandboxing lands.
- Admin CRUD has no auth yet.

## Stack

Go 1.27 · Fiber v3 · SQLite (`modernc.org/sqlite`, no CGO)

## Run

```bash
cd inflow-app-gateway
cp .env.example .env   # optional
go run ./cmd/api
# or: make run
```

Default listen: `:8095`. Database file: `data/apps.db`.

| Env | Default | Purpose |
|-----|---------|---------|
| `LISTEN_ADDR` | `:8095` | HTTP bind |
| `DATABASE_PATH` | `data/apps.db` | SQLite path |
| `CORS_ORIGINS` | `*` | Comma-separated origins |
| `FLOMORPHIC_URL` | _(empty)_ | FloMorphic API base |
| `FLOMORPHIC_JWT_SECRET` | _(empty)_ | Shared secret to mint admin bearer for FloMorphic trigger CRUD |
| `FLOMORPHIC_HOOK_ALLOW_IP` | `127.0.0.1,::1` | IPs FloMorphic accepts for open-app webhook proxy |
| `HTTP_TIMEOUT_SEC` | `20` | Outbound HTTP / FloMorphic timeout |

## App document

```json
{
  "title": "Leave request",
  "slug": "leave-request",
  "status": "published",
  "auth": { "mode": "open" },
  "routes": [
    {
      "path": "",
      "kind": "front",
      "front": {
        "entry": "index.html",
        "files": {
          "index.html": { "contentType": "text/html; charset=utf-8", "body": "<!DOCTYPE html>…" },
          "app.js": { "contentType": "text/javascript; charset=utf-8", "body": "fetch('/a/leave-request/submit', { method: 'POST', body: '{}' })" }
        }
      }
    },
    {
      "path": "submit",
      "kind": "flow",
      "methods": ["POST"],
      "flow": { "flowId": "flow_…", "contextMode": "new" }
    }
  ]
}
```

Create:

```bash
curl -sS -X POST http://127.0.0.1:8095/api/apps \
  -H 'Content-Type: application/json' \
  -d @app.json
```

Open `http://127.0.0.1:8095/a/leave-request/` or iframe that URL. The page's
JS posts to `/a/leave-request/submit`.

## Documentation and playground

With the API running: **http://127.0.0.1:8095/docs** (hub) ·
**http://127.0.0.1:8095/playground**. On Unexos: `/app-gateway/docs` and
`/app-gateway/playground`.

| Resource | Location |
|----------|----------|
| Unexos Apps tutorial (make / use) | [`docs/unexos-apps.md`](docs/unexos-apps.md) |
| User manual (auth, embed, API) | [`docs/manual.md`](docs/manual.md) |
| Vue / compiled fronts | [`docs/vue-front.md`](docs/vue-front.md) |
| **inflow-js (forms, sandbox)** | [GitHub](https://github.com/Inflowenger/inflow-js) · [`docs/inflow-js.md`](docs/inflow-js.md) |
| Playground + samples | [`docs/playground.md`](docs/playground.md) |
| Agent skill (`inflow-app`) | [`skills/inflow-app/SKILL.md`](skills/inflow-app/SKILL.md) |
| App / Unexos MCP (later) | [`docs/mcp-roadmap.md`](docs/mcp-roadmap.md) |

For modern UI, use **[inflow-js on GitHub](https://github.com/Inflowenger/inflow-js)** (`plugin-form-builder`, `plugin-sandbox`, `ui-compile`) and [`docs/inflow-js.md`](docs/inflow-js.md) for Unexos + `/app-gateway`. App Gateway fronts are normal web apps that call `/a/…` flow URLs once built.

## Layout

```
cmd/api/main.go
internal/config
internal/models
internal/store
internal/flomorphic
internal/hooks
internal/httpapi          # Fiber routes + embedded web/embed.html
```
