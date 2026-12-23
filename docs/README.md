# inflow-app-gateway documentation

The **App Gateway** publishes **apps**: stable short URLs under `/a/{key}/` that serve a
**GET front** (HTML, JS, CSS, or a redirect to a hosted SPA) and **flow routes** that
proxy to FloMorphic webhooks. Client code does not discover “actions” by name — it calls
the URLs you publish, the same way it would call a FloMorphic `/hooks/:slug` endpoint.

**Live on a running gateway:** [/docs](/docs) (hub) · [/playground](/playground) ·
raw Markdown at `/docs/{file}.md`. On the Unexos appliance the same paths sit under
`/app-gateway` (for example `/app-gateway/docs`).

| Audience | Start here |
|----------|------------|
| Unexos operators & builders (make / use apps) | [Unexos Apps tutorial](./unexos-apps.md) |
| Full manual (auth, embed, API) | [User manual](./manual.md) |
| Front-end authors (Vue, Vite, React, compiled panels) | [Vue and compiled fronts](./vue-front.md) |
| Local testing | [Playground](./playground.md) |
| Coding agents (Cursor, Claude Code, …) | [`../skills/inflow-app/SKILL.md`](../skills/inflow-app/SKILL.md) |
| Flow design via MCP (today) | [FloMorphic MCP](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md) |
| Unexos / App MCP (later — dashboards, charts, apps) | [MCP roadmap](./mcp-roadmap.md) |

**Division of labour:** FloMorphic = business logic and flows · App Gateway = fronts +
flow URLs · Unexos Apps UI = register and manage apps · inflow-js = easier modern fronts
(Vue/React) when you want more than static HTML. A future MCP server will wrap apps,
dashboard builder, and chart builder for AI assistants; until then these docs + REST +
the skill are the contract.

Related JavaScript packages and the plugin-form lab live in
[inflow-js](https://github.com/Inflowenger/inflow-js) (`plugin-form-builder`,
`plugin-sandbox`, `ui-compile`, `flow-trace`). App fronts **reuse the same Vue compile
toolchain** when you want a rich panel, but they mount as a normal web app and call flow
URLs — they do not use the plugin `guest(host)` sandbox API unless you deliberately share
that bundle.