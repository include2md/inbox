# Inbox Service

## Run locally

```bash
docker compose up -d --build
```

## Run tests

```bash
go test ./... -v
```

## Smoke check

```bash
bash deploy/scripts/smoke.sh
```

## nats.ws demo (browser)

1. Start services:

```bash
docker compose up -d --build
```

2. Serve static demo:

```bash
python3 -m http.server 8080 -d web/natsws-demo
```

3. Open `http://localhost:8080`, keep defaults, click `Connect`.

4. Publish a test event (replace user id as needed):

```bash
docker run --rm --network inbox_default natsio/nats-box:latest \
  nats pub "TW.XX.user.u123.inbox.message.inserted" '{"messageId":"msg_demo","title":"hello from nats.ws"}' \
  --server nats://nats:4222
```

The page will print received payloads in the Events panel.

## NATS interfaces
- Commands:
  - `TW.XX.inbox.command.list`
  - `TW.XX.inbox.command.get`
  - `TW.XX.inbox.command.create`
  - `TW.XX.inbox.command.read`
  - `TW.XX.inbox.command.delete`
- Frontend push:
  - `TW.XX.user.<user_id>.inbox.>`
