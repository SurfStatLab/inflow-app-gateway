# Playground and samples

Use the playground to **smoke-test** a running gateway without Unexos.

## Built-in playground UI

With the API running:

```bash
make run   # default :8095
```

Open **http://127.0.0.1:8095/playground**

When the gateway is reached through Unexos (Vite `/app-gateway` proxy or the
appliance nginx mount), use **`/app-gateway/playground`** on the panel origin
instead. The playground/docs pages infer that mount so in-page links, health
checks, and `GET /api/apps` stay under `/app-gateway`. Bare `/playground` on the
panel host is a Vue catch-all and lands on Dashboards.

The page:

- Checks `/healthz` (or `/app-gateway/healthz` when proxied)
- Lists apps from `GET /api/apps`
- Links to each app’s `/a/{key}/` and `/embed/{id}` (prefixed when proxied)
- Documents the leave-request and Vue SPA samples

> The admin API is unauthenticated. Run the gateway on localhost for playground use.

## Samples

| Sample | What it shows |
|--------|----------------|
| [`samples/leave-request/`](../samples/leave-request/) | Inline HTML + JS → `POST /a/leave-request/submit` |
| [`samples/vue-spa/`](../samples/vue-spa/) | Vite Vue build → pack all `dist/` files into an app |

### Leave request

```bash
# Terminal 1
make run

# Terminal 2 — set flow id in app.json or export FLOW_ID=flow_…
export FLOW_ID=flow_your_id
make sample
```

Browse http://127.0.0.1:8095/a/leave-request/

### Vue SPA

```bash
cd samples/vue-spa
npm install && npm run build
FLOW_ID=flow_… APP_SLUG=demo-vue ./pack-and-register.sh
```

Browse http://127.0.0.1:8095/a/demo-vue/

## Docs hub

Open **http://127.0.0.1:8095/docs** for rendered tutorials, the **[inflow-js](./inflow-js.md)**
guide, and try/test links to the lab. On the Unexos appliance use `/app-gateway/docs`.
Raw `.md` for agents: `/docs/{file}.md`.

## Unexos end-to-end

Full walkthrough: [Unexos Apps tutorial](./unexos-apps.md).

1. Start FloMorphic + gateway (`8095`) + Unexos panel (dev proxy to `/app-gateway`).
2. Design a flow (editor or FloMorphic MCP).
3. **Apps → New app** — upload front folder or attach flow routes.
4. Open the app link from the list; confirm network tab shows POST to `/a/...`.

## curl-only register

```bash
curl -sS -X POST http://127.0.0.1:8095/api/apps \
  -H 'Content-Type: application/json' \
  -d @samples/leave-request/app.json
```

## inflow-js lab (use this for UI work)

Gateway playground proves **registration and flow URLs**. For **forms, renderers, and
sandbox guests**, use **[inflow-js](./inflow-js.md)** — that is the stack Unexos and
FloMorphic expect for rich UI.

```bash
git clone https://github.com/Inflowenger/inflow-js.git
cd inflow-js && pnpm install && pnpm -r build
pnpm --filter @inflowenger/lab dev
```

Then open **http://127.0.0.1:5173/#/form-builder/preview** and **/#/sandbox**. Full package
map and workflow: [inflow-js guide](./inflow-js.md).

The lab does not register apps on this gateway; after you like a prototype, build a Vite SPA
([Vue fronts](./vue-front.md)) and smoke-test it here with `make sample` / `vue-spa`.