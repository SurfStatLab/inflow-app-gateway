# MCP roadmap — flows today, apps next

> **Status:** Unexos MCP ships on **unexos-api** at `/mcp` (Streamable HTTP).
> Docs: [unexos-api/docs/mcp.md](../../SurfStatProject/Unexos-Project/unexos-api/docs/mcp.md)
> (sibling path may differ). Agents: pair FloMorphic MCP (`flo_*`) with Unexos
> `app_*` / `unexos_guide`. Humans: [Unexos Apps](./unexos-apps.md) + this repo’s
> [inflow-app skill](../skills/inflow-app/SKILL.md).

## Today: FloMorphic MCP (flows)

FloMorphic API mounts an MCP server at **`/mcp`** (Streamable HTTP). Agents use it to
design, import, export, and run workflows — the same operations as the canvas.

| Concern | MCP home |
|---------|----------|
| List / export / import flows | `flo_list_workflows`, `flo_export_workflow`, `flo_import_workflow` |
| Patch designer graph | `flo_plan_patch`, `flo_apply_patch` |
| Start runs, HITL, memory, triggers | see [mcp.md](https://github.com/Inflowenger/getting-started/blob/main/docs/mcp.md) |

**Agent skill:** point coding agents at FloMorphic docs + MCP tool descriptions; no
separate skill file is required in this repo for flow design.

**Typical pairing with App Gateway (manual today):**

1. Agent imports a workflow → obtains `flow_…`.
2. Human or agent registers `app.json` via `POST /api/apps` or Unexos Apps UI.
3. Browser opens `/a/{slug}/` and POSTs to flow routes.

## Today: coding agents without MCP (apps)

Use **[`skills/inflow-app/SKILL.md`](../skills/inflow-app/SKILL.md)** in this repository.
It encodes the app document contract, webhook constraints, Vue/Vite packaging, and
registration steps — mirroring how `inflow-plugin` skills encode plugin authoring.

## Shipped: Unexos MCP (apps + BI)

Hosted on **unexos-api** `/mcp` (not the gateway process) so one assistant URL
covers apps (via `APP_GATEWAY_URL`) plus native charts/dashboards.

| Tool | Purpose |
|------|---------|
| `unexos_guide` / `unexos_status` | Builder guide + gateway health |
| `app_list` / `app_get` | Apps from gateway store |
| `app_import` | Create/update; optional `dryRun` |
| `app_bind_flow` | Flow route + webhook provisioning on gateway |
| `app_set_front` | Hosted files or `front.module` |
| `app_validate` / `app_delete` | Local checks / remove |
| `chart_*` / `dashboard_*` | Native Unexos BI |

**Still later:**

- Bind apps to dashboard iframe tiles from MCP.
- Authenticated admin MCP when `/api/apps` gains auth.
- Optional second mount inside the gateway process (not required for agents).

## Comparison

```mermaid
flowchart TB
  subgraph today [Shipped]
    FMCP["FloMorphic /mcp"]
    UMCP["Unexos /mcp"]
    GWREST["App Gateway REST /api/apps"]
    UNW["Unexos Apps UI"]
  end
  Agent["Coding agent"]
  Agent --> FMCP
  Agent --> UMCP
  UMCP --> GWREST
  Human["Operator"] --> UNW
  UNW --> GWREST
```