# inflow-app-gateway

Standalone **App Gateway** for Inflowenger: register embeddable apps (schema +
optional JS/Vue/React renderer + named actions) and serve them by stable id.

Unexos (and other products) can call this API later for “Add app”. The gateway
only needs FloMorphic when an action has `kind: "flow"`.

## Status — step 1

- `POST /api/apps` — create app (minted UUID is the embed key)
- `GET /api/apps`, `GET/PUT/DELETE /api/apps/:id`
- `GET /embed/:id` — thin HTML shell that loads the app and mounts the guest
- `POST /api/apps/:id/actions/:actionId` — invoke `flow` or `http` actions

### Auth (deferred)

**This service has no authentication or authorization yet.** Anyone who can
reach the port can create, read, update, delete, and invoke apps. Do not expose
it on a public network.

A later Unexos admin flow will let operators select an **external auth system**;
the gateway should accept tokens from that IdP rather than implement login
itself. CORS is open (`CORS_ORIGINS=*`) for embed hosts until then.

### Security notes for early use

- `kind: "http"` actions can call arbitrary URLs (SSRF risk). Add an allow-list
  before production.
- Renderer `code` runs in the embed page as an ES module (blob URL). Treat
  authoring as trusted-admin until sandbox + integrity enforcement lands.

## Stack

Go 1.27 · Fiber v3 · SQLite (`modernc.org/sqlite`, no CGO)

## Sample (end-to-end)

With the gateway running in one terminal (`make run`), in another:

```bash
make sample
```

That registers [`samples/leave-request`](samples/leave-request) and prints an
`/embed/<id>` URL. Open it, submit the form, and confirm the action result
shows `ok: true` (httpbin echo).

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
| `FLOMORPHIC_URL` | _(empty)_ | FloMorphic API base for `flow` actions |
| `FLOMORPHIC_JWT_SECRET` | _(empty)_ | Shared secret to mint admin bearer for FloMorphic |
| `HTTP_TIMEOUT_SEC` | `20` | Outbound HTTP / FloMorphic timeout |

## App document

```json
{
  "title": "Leave request",
  "slug": "leave-request",
  "status": "draft",
  "form": {
    "jsonschema": "{\"type\":\"object\",\"properties\":{\"days\":{\"type\":\"integer\",\"title\":\"Days\"}}}",
    "renderer": {
      "type": "remote",
      "framework": "js",
      "code": "export default async function guest(host) { host.root.textContent = 'Hello'; return { getValues: () => ({ days: 1 }) }; }"
    }
  },
  "actions": [
    {
      "id": "submit",
      "title": "Submit",
      "kind": "http",
      "http": { "method": "POST", "url": "https://httpbin.org/post" }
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

Open `http://127.0.0.1:8095/embed/<id>` or iframe that URL from another host.

## Layout

```
cmd/api/main.go
internal/config
internal/models
internal/store
internal/flomorphic
internal/actions
internal/httpapi          # Fiber routes + embedded web/embed.html
```

## Later

- Unexos “App” menu + Add app UI calling this API
- External IdP selection in Unexos; gateway JWT/OAuth middleware
- Publish/draft gating, renderer integrity, HTTP allow-lists
