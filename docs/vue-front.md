# Building a Vue front and registering it as an app

There are **two** Vue-related paths in the Inflow ecosystem. Do not mix them up.

| Use case | Output | Runs in | Calls flows how |
|----------|--------|---------|-----------------|
| **Plugin node custom drawer** | `ui/renderer-vue.js` from `@inflowenger/ui-compile` | FloMorphic `@inflowenger/plugin-sandbox` (`guest(host)` API) | Plugin actions / runtime — not App Gateway |
| **Unexos / App Gateway front** | Vite (or static) build: `index.html` + JS/CSS assets | Browser at `/a/{slug}/` | `fetch('/a/{slug}/{flowPath}', …)` |

This document is for the **second** row.

**Before you scaffold:** read the gateway [inflow-js guide](./inflow-js.md) and run the
[inflow-js lab](https://github.com/Inflowenger/inflow-js/tree/master/lab) (`pnpm --filter
@inflowenger/lab dev`) to try form-builder and sandbox. That is the supported path for modern
Inflowenger UI; this doc covers how to **ship** the Vite build on App Gateway.

For plugin drawers (first row), read
[inflow-js/docs/creating-plugin-forms.md](https://github.com/Inflowenger/inflow-js/blob/master/docs/creating-plugin-forms.md)
and [`packages/ui-compile/README.md`](https://github.com/Inflowenger/inflow-js/blob/master/packages/ui-compile/README.md).

## Option A — Vue from a CDN (no build step)

Good for prototypes. Import Vue in a module script and post to your flow URL (same
origin as the gateway):

```html
<script type="module">
import { createApp, ref } from 'https://unpkg.com/vue@3/dist/vue.esm-browser.js'
createApp({
  setup() {
    const days = ref(1)
    async function submit() {
      const res = await fetch('/a/my-app/submit', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ days: days.value }),
      })
      console.log(await res.text())
    }
    return { days, submit }
  },
  template: `<div><input v-model.number="days" type="number" /><button @click="submit">Go</button></div>`,
}).mount('#app')
</script>
```

Upload `index.html` (and any extra files) via Unexos **folder upload** or `front.files`
in `app.json`.

## Option B — Vite Vue SPA (compiled panel)

Production panels should use **Vite + Vue 3**, build to static files, and register every
asset with the gateway so `/a/my-app/assets/index-….js` resolves correctly.

### 1. Scaffold

The repo includes a minimal template:

```bash
cd samples/vue-spa
npm install
npm run build
./pack-and-register.sh   # needs gateway on :8095 and FLOW_ID in env
```

See [`samples/vue-spa/README.md`](../samples/vue-spa/README.md) for env vars and slug.

### 2. Vite `base` must match the app URL

Assets are loaded relative to `/a/{slug}/`. In `vite.config.ts`:

```ts
export default defineConfig({
  base: './',   // relative asset URLs — works under /a/my-app/
  // …
})
```

Avoid `base: '/'` unless you also host the SPA at the site root via `front.module`.

### 3. Call flow routes with relative or absolute paths

From a page served at `/a/my-app/`:

```ts
await fetch('submit', { method: 'POST', … })           // relative — recommended
await fetch('/a/my-app/submit', { method: 'POST', … }) // absolute — also fine on same host
```

If the app uses `auth.mode: required`, add the same headers FloMorphic expects
(`Authorization`, `X-Signature`, etc.) — the gateway forwards them.

### 4. Register hosted files

Each file under `dist/` becomes one entry in `front.files`:

```json
{
  "path": "",
  "kind": "front",
  "front": {
    "entry": "index.html",
    "files": {
      "index.html": { "contentType": "text/html; charset=utf-8", "body": "…" },
      "assets/index-abc123.js": { "contentType": "text/javascript; charset=utf-8", "body": "…" }
    }
  }
}
```

`pack-and-register.sh` builds this JSON from `dist/` automatically. The 2 MiB cap applies
to the **sum** of all bodies — keep bundles small (lazy routes, no huge source maps in prod).

## Option C — Remote SPA (`front.module`)

When the panel is too large for inline hosting, deploy the Vite `dist/` to any static host
(S3, nginx, Unexos static bucket, …) and set:

```json
"front": { "module": "https://cdn.example.com/my-app/index.html" }
```

A GET on `/a/my-app/` **redirects** to that URL. Flow routes stay on the gateway origin
(`/a/my-app/submit`); your SPA must use absolute URLs (or configure the public gateway base).

## Reusing `@inflowenger/ui-compile` output

`ui-compile` bundles a **sandbox guest** (`export default async function guest(host)`).
That module is **not** a drop-in Vite entry for App Gateway unless you write a thin
`index.html` that loads it and bridges `host` to your own mount logic.

For new app fronts, prefer a normal Vite app. Use `ui-compile` when the UI also ships
inside a FloMorphic **plugin** form.

## JSON Forms inside an app (optional)

npm-install `@inflowenger/plugin-form-builder` in your Vite app the same way FloMorphic does
— register `InflowUiPlugin`, wire actions, render `JsonForms`. Follow the
[inflow-js guide](./inflow-js.md): prototype in the lab **first**, then embed in the SPA.
The gateway only serves the built assets.

## Checklist before publish

- [ ] `flowId` exists and compiles on FloMorphic
- [ ] Gateway env: `FLOMORPHIC_URL`, `FLOMORPHIC_JWT_SECRET`
- [ ] Flow route path matches what the front calls
- [ ] `status: published` when operators should use it
- [ ] Auth policy matches exposure (open vs required)
- [ ] Total `front.files` size under 2 MiB