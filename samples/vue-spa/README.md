# Sample: Vite + Vue front on App Gateway

Builds a small Vue 3 SPA and registers every file under `dist/` as `front.files`, plus one
`POST` flow route (default path `run`).

## Prerequisites

- Gateway running (`make run` from repo root)
- `FLOMORPHIC_URL` + `FLOMORPHIC_JWT_SECRET` on the gateway for webhook bind
- A FloMorphic `flow_…` id

## Register

```bash
export FLOW_ID=flow_your_id
export APP_SLUG=demo-vue   # optional
chmod +x pack-and-register.sh
./pack-and-register.sh
```

Open http://127.0.0.1:8095/a/demo-vue/

## Local Vite dev (without gateway)

`npm run dev` serves the UI on Vite’s port. Flow `fetch('run')` only works when the page is
served from `/a/{slug}/`; use the pack script for integrated tests.

See [`../../docs/vue-front.md`](../../docs/vue-front.md) for `base: './'`, auth headers, and
`front.module` hosting.