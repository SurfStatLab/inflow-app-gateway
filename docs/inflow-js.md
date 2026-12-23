# inflow-js — forms, sandbox, and modern fronts

**Canonical repo:** [github.com/Inflowenger/inflow-js](https://github.com/Inflowenger/inflow-js)

Use that repository when you want more than hand-written HTML in an app front, or when you are
building **FloMorphic plugin** configuration UI. The App Gateway only serves static assets and
proxies flow URLs; rich UI is built with npm packages from **inflow-js**, then registered on
Unexos via **Apps** and `/app-gateway`.

## If you develop on Unexos (dev or deployed)

You work on **this panel origin** and **`/app-gateway`** — not another local Vite port.

| Step | Where |
|------|--------|
| Package source & README | [**inflow-js on GitHub**](https://github.com/Inflowenger/inflow-js) |
| JSON Schema / `x-inflow-ui` / `@form` | [creating-plugin-forms.md](https://github.com/Inflowenger/inflow-js/blob/master/docs/creating-plugin-forms.md) |
| Plugin sandbox (`remote` / `iframe`, `guest(host)`) | [packages/plugin-sandbox](https://github.com/Inflowenger/inflow-js/tree/master/packages/plugin-sandbox) |
| JSON Forms renderers | [packages/plugin-form-builder](https://github.com/Inflowenger/inflow-js/tree/master/packages/plugin-form-builder) |
| Compile plugin guest bundles | [packages/ui-compile](https://github.com/Inflowenger/inflow-js/tree/master/packages/ui-compile) |
| Register app on Unexos | **Apps** (`/apps`) → fronts at `/app-gateway/a/{slug}/` |
| How apps bind flows (this repo) | [Unexos Apps tutorial](./unexos-apps.md) · [Vue fronts](./vue-front.md) |
| Smoke-test gateway | `/app-gateway/playground` on the same host as Unexos |

## How inflow-js fits your work

| Goal | What you do |
|------|-------------|
| Rich **Unexos app** front | Install packages from [inflow-js](https://github.com/Inflowenger/inflow-js) in your Vite app → build → upload via **Apps** |
| **Plugin** custom drawer | `ui-compile` + `plugin-sandbox` — runs in **FloMorphic**, see GitHub docs above |

## App Gateway vs plugin drawer

| | **App Gateway front** | **FloMorphic plugin `@form` guest** |
|--|------------------------|-------------------------------------|
| Runs at | `/app-gateway/a/{slug}/` (via Unexos) | FloMorphic node settings (`plugin-sandbox`) |
| Entry | Normal `index.html` + Vite build | `ui-compile` → `renderer-*.js` with `guest(host)` |
| Calls flows | `fetch` to `/app-gateway/a/{slug}/{path}` | Plugin actions / runtime — not gateway URLs |

## Typical workflow (Unexos developer)

1. **Design the flow** in FloMorphic (canvas or FloMorphic MCP).
2. **Build the UI** using [inflow-js](https://github.com/Inflowenger/inflow-js) packages in your Vite project (or plain HTML for small apps).
3. **Register** via Unexos **Apps** (or `POST /app-gateway/api/apps` on the appliance).
4. **Test** on `/app-gateway/playground` and open `/app-gateway/a/{slug}/`.

## Read next

| Doc | Topic |
|-----|--------|
| [Vue fronts](./vue-front.md) | `base: './'`, pack `dist/`, optional JSON Forms in the SPA |
| [Unexos Apps](./unexos-apps.md) | Operator path and developer path |
| [Playground](./playground.md) | Gateway samples on `/app-gateway` |