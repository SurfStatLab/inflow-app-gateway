# inflow-js — forms, sandbox, and modern fronts

**Use [inflow-js](https://github.com/Inflowenger/inflow-js)** when you want more than hand-written
HTML in an app front, or when you are building **FloMorphic plugin** configuration UI. The App
Gateway only serves static assets and proxies flow URLs; **all rich UI work happens in your
browser bundle**, and inflow-js is the supported JavaScript stack for that in the Inflowenger
ecosystem.

## When to reach for inflow-js

| You are building… | Start here in inflow-js |
|-------------------|-------------------------|
| Schema-driven forms with actions and notifications | [`@inflowenger/plugin-form-builder`](https://github.com/Inflowenger/inflow-js/tree/master/packages/plugin-form-builder) |
| Custom plugin drawer UI (Vue / React / vanilla guest) | [`@inflowenger/plugin-sandbox`](https://github.com/Inflowenger/inflow-js/tree/master/packages/plugin-sandbox) + [`@inflowenger/ui-compile`](https://github.com/Inflowenger/inflow-js/tree/master/packages/ui-compile) |
| Prototype schemas and sandbox guests **without** FloMorphic or a gateway | [**inflow-js lab**](https://github.com/Inflowenger/inflow-js/tree/master/lab) |
| Trace / debug engine runs (not app-specific) | [`@inflowenger/flow-trace`](https://github.com/Inflowenger/inflow-js/tree/master/packages/flow-trace) |

Human-oriented protocol docs:

- [creating-plugin-forms.md](https://github.com/Inflowenger/inflow-js/blob/master/docs/creating-plugin-forms.md) — JSON Schema, `x-inflow-ui`, `@form` renderers
- [packages/plugin-sandbox README](https://github.com/Inflowenger/inflow-js/tree/master/packages/plugin-sandbox) — `remote` vs `iframe` guests, `guest(host)` contract

## Run the lab (recommended first step)

The lab is a local Vite app. It does **not** replace App Gateway testing ([playground](./playground.md)),
but it is the fastest way to **learn and try** form-builder and sandbox before you ship a Vue SPA
to `/a/{slug}/`.

```bash
git clone https://github.com/Inflowenger/inflow-js.git
cd inflow-js
pnpm install
pnpm -r build
pnpm --filter @inflowenger/lab dev
```

Default URL: **http://127.0.0.1:5173** (hash routes):

| Lab route | What you try |
|-----------|----------------|
| `/#/` | Overview of packages |
| `/#/form-builder/preview` | Live JSON Schema / UI schema → Inflow renderers |
| `/#/form-builder/debug-enum` | Renderer regression check |
| `/#/sandbox` | Same schema in `jsonforms`, `remote`, and `iframe` modes with Vue/React/vanilla guests |

On the gateway **docs hub** (`/docs` or `/app-gateway/docs`), the **Try & test** panel links to
these routes when your lab origin is reachable.

## App Gateway vs plugin drawer

Do not mix the two deployment models:

| | **App Gateway front** | **FloMorphic plugin `@form` guest** |
|--|------------------------|-------------------------------------|
| Runs at | `/a/{slug}/` (this gateway) | FloMorphic node settings (`plugin-sandbox`) |
| Entry | Normal `index.html` + Vite build | `ui-compile` → `renderer-*.js` with `guest(host)` |
| Calls flows | `fetch` to `/a/{slug}/{path}` | Plugin actions / runtime — not gateway URLs |

You **should still use inflow-js** for gateway apps when you want JSON Forms, shared widgets, or
the same Vite settings as plugin authors — see [Vue fronts](./vue-front.md). Compile with a
**standard Vite app**, not the sandbox guest entry, unless you deliberately bridge `guest(host)`.

## Typical workflow

1. **Design the flow** in FloMorphic (canvas or FloMorphic MCP).
2. **Prototype the UI** in the inflow-js lab (forms and/or sandbox pages).
3. **Scaffold** `samples/vue-spa` or your own Vite app; optionally add `plugin-form-builder`.
4. **Smoke-test** registration and flow POSTs on this gateway ([playground](./playground.md)).
5. **Publish** via Unexos **Apps** or `POST /api/apps`.

## Read next

| Doc | Topic |
|-----|--------|
| [Vue fronts](./vue-front.md) | `base: './'`, pack `dist/`, optional JSON Forms in the SPA |
| [Unexos Apps](./unexos-apps.md) | Operator path and developer path |
| [Playground](./playground.md) | Gateway-only samples and health checks |