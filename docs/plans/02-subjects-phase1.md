# Inbox Service – NATS Subjects (Phase 1)

## Stream
stream: inbox-stream

subjects:
TW.XX.inbox.>

## Consumer
consumer durable name: inbox-connector

## Naming Convention
TW.XX.<context>.<entity>.<action>

Example:
TW.XX.inbox.message.inserted

## Domain Events
TW.XX.inbox.message.inserted
TW.XX.inbox.message.notified
TW.XX.inbox.message.read
TW.XX.inbox.message.deleted

## Commands
TW.XX.inbox.command.list
TW.XX.inbox.command.get
TW.XX.inbox.command.read
TW.XX.inbox.command.delete

## Frontend Push Events
TW.XX.user.<user_id>.inbox.message.inserted
TW.XX.user.<user_id>.inbox.message.updated
TW.XX.user.<user_id>.inbox.message.deleted
TW.XX.user.<user_id>.inbox.unread.changed

Frontend subscription pattern:
TW.XX.user.<user_id>.inbox.>