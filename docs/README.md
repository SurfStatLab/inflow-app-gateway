# inflow-app-gateway documentation

The **App Gateway** publishes **apps**: stable short URLs under `/a/{key}/` that serve a
**GET front** (HTML, JS, CSS, or a redirect to a hosted SPA) and **flow routes** that
proxy to FloMorphic webhooks. Client code does not discover “actions” by name — it calls
the URLs you publish, the same way it would call a FloMorphic `/hooks/:slug` endpoint.

**Live on a running gateway:** [/docs](/docs) (rendered hub + try/test panels) ·
[/playground](/playground) · raw Markdown at `/docs/{file}.md` for agents and curl. On the
Unexos appliance the same paths sit under `/app-gateway` (for example `/app-gateway/docs`).

| Audience | Start here |
|----------|------------|
| Unexos operators & builders (make / use apps) | [Unexos Apps tutorial](./unexos-apps.md) |
| Full manual (auth, embed, API) | [User manual](./manual.md) |
| Front-end authors (Vue, Vite, React, compiled panels) | [Vue and compiled fronts](./vue-front.md) |
| **Forms, sandbox, modern UI (use inflow-js)** | [**GitHub: inflow-js**](https://github.com/Inflowenger/inflow-js) · [gateway guide](./inflow-js.md) |
| Local testing | [Playground](./playground.md) |
| Coding agents (Cursor, Claude Code, …) | [`../skills/inflow-app/SKILL.md`](../skills/inflow-app/SKILL.md) |
| Flow design via MCP (today) | [FloMorphic MCP](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md) |
| Unexos / App MCP (later — dashboards, charts, apps) | [MCP roadmap](./mcp-roadmap.md) |

**Division of labour:** FloMorphic = business logic and flows · App Gateway = fronts +
flow URLs · Unexos Apps UI = register and manage apps · **[inflow-js on GitHub](https://github.com/Inflowenger/inflow-js)** =
schema-driven forms, plugin sandbox, and the Vue/React toolchain you should use when static
HTML is not enough. A future MCP server will wrap apps, dashboard builder, and chart builder
for AI assistants; until then these docs + REST + the skill are the contract.

If you are writing or compiling front-end UI for Inflowenger, **start at
[github.com/Inflowenger/inflow-js](https://github.com/Inflowenger/inflow-js)**, then register the
built assets on this gateway — see the [gateway inflow-js guide](./inflow-js.md) for Unexos paths.