# Sample: Vue + FloMorphic flow (legacy manifest)

`app.json` here still uses the retired `form` + `actions` shape. The gateway migrates
that on read, but new work should use `routes` only.

| Instead use | Docs |
|-------------|------|
| Inline HTML/JS | [`samples/leave-request`](../leave-request/) |
| Vite Vue SPA | [`samples/vue-spa`](../vue-spa/) + [`docs/vue-front.md`](../../docs/vue-front.md) |
