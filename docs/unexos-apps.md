# Unexos Apps — make and use an app

This is the **operator and developer path** inside Unexos. For the full contract,
auth matrix, and API shapes see the [user manual](./manual.md). For Vue/Vite
packaging see [Vue fronts](./vue-front.md). For schema-driven forms and plugin-style UI,
use **[inflow-js](./inflow-js.md)** (lab + packages) before you ship a front. For a
gateway-only smoke test see the [playground](./playground.md).

## What an app is

An **app** is a published surface on the **App Gateway**:

1. **Front (optional)** — a page operators open or embed (`GET /a/{slug}/`).
2. **Flow URLs** — short paths that proxy to FloMorphic webhooks
   (`POST /a/{slug}/{path}`).

Business logic stays in **FloMorphic**. The gateway only binds URLs and serves
the front. Unexos **Apps** is the UI that writes the app document to the gateway.

```text
Browser / iframe
    │  GET  front
    │  POST flow URL
    ▼
App Gateway  (/app-gateway in the Unexos image)
    │  proxy + auth headers
    ▼
FloMorphic webhook  →  Fractal runtime
```

## Prerequisites

| Piece | Local dev | Unexos appliance |
|-------|-----------|------------------|
| FloMorphic | API + JWT secret | Already on `inflow_net` |
| inflow-app-gateway | `:8095` | nginx `/app-gateway/` |
| Unexos panel | Vite proxies `/app-gateway` | Same origin `/app-gateway` |

If the Apps screen says the gateway is not configured, start the gateway (dev) or
set `VITE_APP_GATEWAY_URL` (custom hosts).

## Path A — operator (Unexos UI only)

1. In FloMorphic, create or import a flow that should run from the browser.
   Note its `flow_…` id.
2. Open **Apps** in Unexos → **Add new app**.
3. Set **title**, optional **slug** (becomes `/a/{slug}/`), **status**
   (`draft` while testing, `published` when ready).
4. **Access** — `Open` for internal demos; `Auth required` when flow URLs must
   carry FloMorphic webhook credentials.
5. **Flow URLs** — add a row, pick the flow, keep the generated short path (or
   set one). One webhook per flow — do not bind the same flow twice.
6. **GET front** (optional) — upload a folder with `index.html` (and assets), or
   set a remote SPA URL. The page’s own JavaScript must call the flow URLs.
7. **Save**. Open the front from the list, or embed
   `<iframe src="/app-gateway/a/{slug}/">` on a dashboard or external site.

Minimal front pattern (also in `samples/leave-request/`):

```js
await fetch('/a/my-app/submit', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ /* payload for the flow */ }),
})
```

On the Unexos appliance, prefer same-origin paths under `/app-gateway`, for
example `fetch('/app-gateway/a/my-app/submit', …)` when the page is hosted by
Unexos rather than by the gateway itself.

## Path B — developer (Vue / React / Vite)

**Use [inflow-js](./inflow-js.md)** to prototype forms and sandbox guests in the
**lab**, then build a normal Vite SPA for the gateway (see [Vue fronts](./vue-front.md)).

1. Optional but recommended: run `pnpm --filter @inflowenger/lab dev` in
   [inflow-js](https://github.com/Inflowenger/inflow-js) and exercise
   **Form preview** and **Sandboxed renderers** before you write app code.
2. Scaffold a normal SPA (`samples/vue-spa/` or your repo).
3. Set Vite `base: './'` so assets resolve under `/a/{slug}/`.
4. Call flow routes with **relative** URLs from the hosted page (`fetch('submit', …)`).
5. Build `dist/`, pack every file into `front.files` (or use
   `pack-and-register.sh`), register via Unexos or `POST /api/apps`.
6. Keep the hosted body total under **2 MiB**, or use `front.module` for a
   remote SPA and absolute flow URLs on the gateway origin.

`plugin-form-builder`, `plugin-sandbox`, and `ui-compile` live in inflow-js. App fronts are
**ordinary web apps** at `/a/{slug}/` — they do not use the plugin `guest(host)` sandbox
unless you deliberately share that bundle ([details](./inflow-js.md)).

## Path C — local playground (no Unexos UI)

1. `make run` in `inflow-app-gateway`.
2. Open `/playground` on the gateway (`:8095`) — health check and list of apps.
   Through Unexos use `/app-gateway/playground` (never bare `/playground` on the
   panel host — that hits the Vue SPA and redirects to Dashboards).
3. Register a sample: `FLOW_ID=flow_… make sample` or
   `samples/vue-spa/pack-and-register.sh`.
4. Browse `/a/{slug}/` (or `/app-gateway/a/{slug}/` via Unexos).

## Designing the flow

Use the FloMorphic canvas, or an agent with **FloMorphic MCP**
(`flo_import_workflow`, `flo_list_workflows`, …). Full tool list:
[getting-started/docs/mcp.md](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md).

**Unexos MCP** (unexos-api `/mcp`) registers apps and can list/upsert charts and
dashboards — see [MCP roadmap](./mcp-roadmap.md) and unexos-api `docs/mcp.md`.
Pair it with **FloMorphic MCP** for `flo_*` flow design. Operators still use this
Apps UI; coding agents can use [`inflow-app` skill](../skills/inflow-app/SKILL.md)
plus `unexos_guide` / `app_import`.

## Checklist

- [ ] Flow compiles and has (or will get) a single webhook trigger
- [ ] Gateway has `FLOMORPHIC_URL` and `FLOMORPHIC_JWT_SECRET`
- [ ] Front calls the same path you registered on the flow route
- [ ] Auth matches how the app will be exposed
- [ ] Published only when operators should use it

## Read next

| Doc | When |
|-----|------|
| [inflow-js](./inflow-js.md) | Forms, sandbox lab, packages — **use this for modern UI** |
| [User manual](./manual.md) | Auth, embed URLs, security, API table |
| [Vue fronts](./vue-front.md) | Vite packaging, remote module, JSON Forms in an SPA |
| [Playground](./playground.md) | Samples and curl-only register |
| [Docs index](./README.md) | Audience map |
