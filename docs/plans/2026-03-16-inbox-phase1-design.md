# Inbox Service Phase 1 Design

## Scope
Build Phase 1 of Inbox service as a single Go service with NATS JetStream, MongoDB, Redis, and frontend notifications via NATS subjects consumable by nats.ws clients.

## Goals
1. Receive external inbox domain events.
2. Persist inbox messages in MongoDB.
3. Support query/mutation through NATS request/reply commands.
4. Maintain unread counters in Redis as rebuildable cache.
5. Publish realtime frontend events to user-scoped NATS subjects.

## Architecture
A monolithic inbox service contains:
- JetStream consumer for `TW.XX.inbox.message.*`.
- Command handlers for `TW.XX.inbox.command.{list,get,read,delete}`.
- MongoDB repository as source of truth.
- Redis unread cache as derived state.
- Frontend event publisher for `TW.XX.user.<user_id>.inbox.>`.

## NATS
### Stream
- Name: `inbox-stream`
- Subjects: `TW.XX.inbox.>`
- Retention: `limits`
- Storage: `file`

### Durable Consumer
- Name: `inbox-connector`
- Ack policy: explicit
- Deliver policy: all

### Domain Events
- `TW.XX.inbox.message.inserted`
- `TW.XX.inbox.message.read`
- `TW.XX.inbox.message.deleted`
- `TW.XX.inbox.message.notified` (accepted but optional behavior in Phase 1)

### Commands (request/reply)
- `TW.XX.inbox.command.list`
- `TW.XX.inbox.command.get`
- `TW.XX.inbox.command.read`
- `TW.XX.inbox.command.delete`

### Frontend Push
- `TW.XX.user.<user_id>.inbox.message.inserted`
- `TW.XX.user.<user_id>.inbox.message.updated`
- `TW.XX.user.<user_id>.inbox.message.deleted`
- `TW.XX.user.<user_id>.inbox.unread.changed`

Frontend clients subscribe to `TW.XX.user.<user_id>.inbox.>` through nats.ws.

## Data Model
Mongo collection: `inbox_messages`
- `message_id` (unique index)
- `user_id` (index)
- `title`, `description`, `category`, `box`
- `status` (`unread|read`)
- `is_deleted` (bool)
- `created_at`, `updated_at`
- `read_at`, `deleted_at` (nullable)

Redis key:
- `inbox:unread:<user_id>` integer unread count cache

## Consistency Rules
- MongoDB is source of truth.
- Redis is best-effort cache and can be rebuilt from MongoDB.
- API success is determined by Mongo result; Redis failures are logged.
- All mutation commands are idempotent.

## Processing Rules
### inserted
- Upsert message in Mongo (`is_deleted=false`).
- If status is unread and message newly visible: increment unread cache.
- Publish message inserted and unread changed event.

### read
- Set status read and `read_at` if currently unread.
- Decrement unread cache when state changes unread -> read.
- Publish message updated and unread changed event.

### deleted
- Set `is_deleted=true` and `deleted_at`.
- Decrement unread cache when deleting unread message.
- Publish message deleted and unread changed event.

## Command Rules
### list
Input: `user_id`, optional pagination cursor/limit placeholder.
Output: non-deleted messages for user sorted by `created_at desc`.

### get
Input: `user_id`, `message_id`.
Output: single non-deleted message.

### read
Input: `user_id`, `message_id`.
Output: updated message state (idempotent).

### delete
Input: `user_id`, `message_id`.
Output: deleted marker response (idempotent).

## Error Handling
- Transient infra failures: do not Ack event, let JetStream redeliver.
- Invalid payload/schema: log and Ack to avoid poison-loop.
- Command reply shape: `{ok, code, message, data}`.

## Observability
- Structured logs with subject, user_id, message_id, latency_ms, result.
- Health endpoints/checks for NATS, Mongo, Redis connectivity.

## Delivery Artifacts
- `docker-compose.yml` for local stack.
- Go service implementation and tests.
- Runbook/readme for local verification flow.
