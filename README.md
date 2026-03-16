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

## NATS interfaces
- Commands:
  - `TW.XX.inbox.command.list`
  - `TW.XX.inbox.command.get`
  - `TW.XX.inbox.command.read`
  - `TW.XX.inbox.command.delete`
- Frontend push:
  - `TW.XX.user.<user_id>.inbox.>`
