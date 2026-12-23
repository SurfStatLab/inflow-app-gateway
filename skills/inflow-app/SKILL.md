---
name: inflow-app
description: Define and ship an Inflowenger App Gateway app — GET front (HTML/JS or Vite Vue SPA) plus flow short URLs proxied to FloMorphic webhooks. Use when the user asks to build a Unexos app, embed a form/page, bind a flow to /a/slug/…, register app.json, package a Vue panel for the gateway, or wire browser fetch to flo hooks. Pair with FloMorphic MCP for flow design. Not for plugin node drawers (use inflow-plugin + ui-compile guest API).
---

# Building an App Gateway app

An **app** is stored by **inflow-app-gateway** and exposed as:

- `GET /a/{key}/…` — **front** (hosted files or redirect to `front.module`)
- `ALL /a/{key}/{path}` — **flow** routes proxied to FloMorphic `/hooks/:slug`

`{key}` is `slug` when set, else minted `id`. Clients call **URLs**, not named actions.

Human docs: [`docs/unexos-apps.md`](../../docs/unexos-apps.md) (start here),
[`docs/manual.md`](../../docs/manual.md), Vue fronts:
[`docs/vue-front.md`](../../docs/vue-front.md). Live hub on a running gateway:
`/docs` · `/playground`. Samples:
[`samples/leave-request/`](../../samples/leave-request/),
[`samples/vue-spa/`](../../samples/vue-spa/).

## When to use

Use this skill when the task involves:

- Registering or updating an app (`POST/PUT /api/apps`)
- Writing a browser front that **POSTs** to `/a/{slug}/{flowPath}`
- Packaging Vite/`dist` assets into `front.files`
- Unexos **Apps** configuration or `VITE_APP_GATEWAY_URL`
- Combining a new front with a FloMorphic flow (often after `flo_import_workflow` via FloMorphic MCP, then Unexos MCP `app_import` / `app_set_front`)

Do **not** use for:

- FloMorphic **plugin** node code → `inflow-plugin` skill
- Plugin sandbox `guest(host)` modules → `@inflowenger/ui-compile` + `creating-plugin-forms.md`
- Extrinsic / fusion nodes

## Non-negotiable rules

1. **At least one route** — every app needs `routes[]` with `kind: front` and/or `kind: flow`.
2. **One webhook per flow** — duplicate `flow.flowId` on two paths in one app fails validation.
3. **FloMorphic trigger limit** — binding a flow that already has a non-webhook schedule fails
   at provision time; one webhook trigger per flow.
4. **Front size** — sum of `front.files[].body` ≤ 2 MiB.
5. **Admin API is open** — do not expose `/api/apps` on the public internet without network controls.
6. **Auth** — `open` → gateway IP on FloMorphic webhook; `required` → gateway forwards
   `Authorization` / `X-Signature` / configured header; FloMorphic verifies (not JWKS today).
7. **No legacy `actions` / `form` for new apps** — server clears them on write; use `routes` only.

## App document shape

```json
{
  "title": "My app",
  "slug": "my-app",
  "status": "published",
  "auth": { "mode": "open" },
  "routes": [
    {
      "path": "",
      "kind": "front",
      "front": {
        "entry": "index.html",
        "files": { "index.html": { "body": "<!DOCTYPE html>…" } }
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

`contextMode: existing` requires `contextId`. Optional `startNodeId` when supported by hook provision.

Remote SPA: `"front": { "module": "https://…/index.html" }` (root GET redirects).

## Procedure

### 1. Obtain or create a flow

- FloMorphic UI, or MCP: `flo_import_workflow` / designer patch tools.
- Record `flow_…` id.

### 2. Run gateway with FloMorphic env

```bash
FLOMORPHIC_URL=http://127.0.0.1:8026
FLOMORPHIC_JWT_SECRET=…   # mints admin bearer for webhook CRUD
```

Without these, apps save but flow routes return 503 until webhooks bind.

### 3. Build the front

| Complexity | Approach |
|------------|----------|
| Simple form | Inline HTML + `fetch('/a/{slug}/{path}', { method:'POST', body: JSON })` — see leave-request sample |
| Vue panel | Vite `base: './'`, build `dist/`, map every file into `front.files` — see `samples/vue-spa/pack-and-register.sh` |
| Large SPA | Host `dist` on CDN; `front.module` URL |

Use **relative** fetch paths from the app origin when possible (`submit` not only absolute).

For **auth.required**, mirror FloMorphic webhook docs in client headers.

### 4. Register

```bash
curl -sS -X POST http://127.0.0.1:8095/api/apps \
  -H 'Content-Type: application/json' \
  -d @app.json
```

Response includes `publicPath`, per-route `publicPath`, `webhookSlug` on flow routes (secrets redacted).

### 5. Verify

- `GET /healthz`
- Open `/a/{slug}/` in browser
- POST from front; confirm FloMorphic run / webhook response
- Unexos: Apps list shows same document via `appGateway.ts` client

Playground UI: `http://127.0.0.1:8095/playground`

## Vue vs plugin ui-compile

| | App front (this skill) | Plugin guest (`ui-compile`) |
|--|------------------------|-----------------------------|
| Entry | `index.html` / Vite main | `ui/vue/main.ts` → `renderer-vue.js` |
| API | `fetch` flow URLs | `guest(host)` sandbox |
| Host | App Gateway `/a/…` | `@inflowenger/plugin-sandbox` |

Do not tell users to drop `renderer-vue.js` on the gateway unless they add an HTML shim.

## Optional: JSON Forms in the SPA

npm-install `@inflowenger/plugin-form-builder` inside the Vite app if the design needs
`x-inflow-ui`. Reference:
[inflow-js](https://github.com/Inflowenger/inflow-js). Gateway only serves static output.

## MCP pairing

- **Flows:** FloMorphic `/mcp` — see [getting-started/docs/mcp.md](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md)
- **Apps (future):** [`docs/mcp-roadmap.md`](../../docs/mcp-roadmap.md) — until then use REST + this skill

## Copy locations

Install for agents by copying `skills/inflow-app/` to:

- Project: `.cursor/skills/inflow-app/` or `.claude/skills/inflow-app/`
- User store: `skills/inflow-app/SKILL.md` under the Cursor user Agent Store

## Checklist before finishing

- [ ] `routes` validates (paths safe, no duplicate flow id)
- [ ] Front calls the correct `publicPath` flow route
- [ ] `FLOW_ID` / webhook provision tested when flows required
- [ ] Documented slug and URLs for the operator
- [ ] No secrets committed in `app.json` (use env + register script)