# User manual — apps, fronts, and flows

This manual is for people using **Unexos** (or any host) who need a **page or form** that
**starts or continues a FloMorphic flow** from the browser, without writing Go or touching
the engine directly.

**Prefer the short path first?** See the [Unexos Apps tutorial](./unexos-apps.md). Live
hub on a running gateway: `/docs` · smoke test: `/playground`.

## Mental model

```mermaid
flowchart LR
  Browser["Browser / iframe"]
  GW["App Gateway /a/key/…"]
  Flo["FloMorphic /hooks/:slug"]
  Engine["Fractal runtime"]

  Browser -->|"GET front (HTML/JS)"| GW
  Browser -->|"POST JSON to /a/key/submit"| GW
  GW -->|"proxy + auth headers"| Flo
  Flo --> Engine
```

An **app** is one JSON document:

| Piece | Purpose |
|-------|---------|
| `title`, `slug`, `status` | Human label, public path key (`/a/{slug}/`), `draft` vs `published` |
| `auth` | `open` (gateway IP allow-list on webhook) or `required` (`static` / `basic` / `jwt` / `hmac` — verified by FloMorphic) |
| `routes[]` | Short URLs on this app |

Each **route** is either:

| `kind` | HTTP | What it does |
|--------|------|----------------|
| `front` | `GET` | Serves hosted files (`front.files`) or redirects the app root to `front.module` (remote SPA URL) |
| `flow` | usually `POST` | Maps `/{path}` to a FloMorphic **flow** via an auto-provisioned webhook |

**Important:** the front does **not** get a magic SDK list of actions. Your JavaScript
(or Vue app) calls the **published** flow URLs, for example
`/a/leave-request/submit`, with `fetch` or `axios`.

FloMorphic allows **one webhook trigger per flow**. You cannot bind the same `flowId` to
two paths on one app.

## Working in Unexos

Unexos ships an **Apps** screen that talks to the standalone App Gateway service.

### Prerequisites

1. **FloMorphic** running with API URL and JWT secret known to the gateway.
2. **inflow-app-gateway** running (default `http://127.0.0.1:8095`).
3. Unexos panel configured:
   - **Local dev:** Vite proxies `/app-gateway` → port 8095 (no env var needed).
   - **Production:** set `VITE_APP_GATEWAY_URL` to the public gateway base URL.

Open **Apps** in the menu. If the gateway is down, the UI shows a configuration hint
(see `en.json` → `apps.notConfigured`).

### Create an app in the UI

1. **New app** — title, optional slug (lowercase `a-z`, digits, hyphens), status.
2. **Auth** — `open` for internal demos; `required` when the webhook must see credentials
   (the gateway forwards headers; FloMorphic verifies).
3. **Routes**
   - **Flow routes** — path segment (e.g. `submit`), FloMorphic `flowId`, context mode
     (`new` vs `existing` + `contextId`), optional HTTP methods (default `POST`).
   - **Front route** — either upload a folder (`index.html` + assets) or set a **module
     URL** for a SPA hosted elsewhere.
4. **Save** — Unexos `POST` or `PUT`s `/api/apps`. The gateway provisions webhooks on
   FloMorphic when `FLOMORPHIC_URL` and `FLOMORPHIC_JWT_SECRET` are set.

### Open and embed

| URL | Use |
|-----|-----|
| `/a/{slug}/` | User-facing front (or redirect to `front.module`) |
| `/embed/{appId}` | Redirects to the front when present; otherwise lists route URLs |
| `/a/{slug}/{flowPath}` | Callable flow endpoint (from your front or any HTTP client) |

Embed in Unexos dashboards or external sites with an `<iframe src="…/a/my-app/">`. GET
front assets are public; protect mutating flow URLs with `auth.mode: required` when
exposed on the internet.

### Plain HTML form (minimal pattern)

See the shipped sample `samples/leave-request/`: `index.html` + `app.js` where
`app.js` posts JSON to `/a/leave-request/submit`. Register after replacing
`REPLACE_WITH_FLOW_ID` in `app.json`:

```bash
./samples/leave-request/register.sh
```

The POST body becomes the webhook payload FloMorphic passes into the flow context
(depending on your trigger node configuration).

### Use inflow-js for richer widgets

**You should use [inflow-js](https://github.com/Inflowenger/inflow-js)** ([gateway guide](./inflow-js.md)) when the front needs JSON Forms,
`x-inflow-ui`, custom renderers, or the same Vue/React compile path as FloMorphic plugins.

- **Plugin node configuration** — `@inflowenger/plugin-form-builder` + `plugin-sandbox` in
  the FloMorphic host ([creating-plugin-forms.md](https://github.com/Inflowenger/inflow-js/blob/master/docs/creating-plugin-forms.md)).
- **App Gateway fronts** — npm-install the same packages in **your** Vite app, then pack `dist/`
  and register via Unexos **Apps** / `/app-gateway` ([Vue fronts](./vue-front.md),
  [inflow-js guide](./inflow-js.md)).

Unexos does not inject form-builder into hosted apps for you; the gateway only serves what
you build. Register on this service via Unexos **Apps** / `/app-gateway`.

## Designing the flow first

Use the FloMorphic canvas or delegate to an agent with **FloMorphic MCP**
(`flo_export_workflow`, `flo_import_workflow`, `flo_start_process`, …). Full tool list:
[getting-started/docs/mcp.md](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md).

Typical agent workflow:

1. Import or patch a workflow until `dryRun` / compile checks pass.
2. Note the `flow_…` id from `flo_list_workflows` or the editor.
3. Register an app whose flow route references that id (Unexos UI, curl, or — soon —
   Unexos app MCP).

## Security checklist

| Topic | Guidance |
|-------|----------|
| Admin API `/api/apps` | **No auth yet** — bind to localhost or a private network |
| Front file size | 2 MiB total per app for hosted bodies |
| Trusted authors | Front HTML/JS runs in the user’s browser with gateway origin — treat uploads as trusted admin content |
| Production auth | Use `auth.mode: required` on internet-facing flow routes |

## API reference (quick)

| Method | Path | Body |
|--------|------|------|
| `POST` | `/api/apps` | `AppInput` (see README) |
| `GET` | `/api/apps` | — |
| `GET/PUT/DELETE` | `/api/apps/:id` | `AppInput` on PUT |
| `GET` | `/healthz` | — |

After create/update, response includes `publicPath` on the app and each route.