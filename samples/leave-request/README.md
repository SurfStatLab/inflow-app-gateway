# Sample: Leave request

Registers an app with a GET front (`index.html` + `app.js`) and a POST short
URL `/a/leave-request/submit` mapped to a FloMorphic flow.

Replace `REPLACE_WITH_FLOW_ID` in `app.json` before registering. The gateway
must have `FLOMORPHIC_URL` and `FLOMORPHIC_JWT_SECRET` set so it can bind a
webhook on that flow.

## Register + open

```bash
./samples/leave-request/register.sh
```

Open `/a/leave-request/`. Submit posts to `/a/leave-request/submit`.
