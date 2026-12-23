# Sample: Vue + FloMorphic flow

Registers a Vue 3 guest renderer whose submit action calls FloMorphic
`POST /process` for **Govern Data · DQ Completeness**.

## Prerequisites

- App Gateway running with FloMorphic configured (see repo `.env.example`)
- FloMorphic API reachable (`FLOMORPHIC_URL`, usually `http://127.0.0.1:8025`)

## Register + open

```bash
./samples/vue-dq-completeness/register.sh
```

Open the printed `/embed/<id>` URL, adjust the fields, click
**Start DQ Completeness flow**, and confirm the status panel shows `ok: true`
with a FloMorphic process `pid`.
