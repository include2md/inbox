# JetStream Configuration (Phase 1)

## Stream
name: inbox-stream

subjects:
TW.XX.inbox.>

retention: limits
storage: file

## Consumer
durable name: inbox-connector

ack policy: explicit
deliver policy: all

Responsibilities:
- consume inbox events
- store messages in MongoDB
- update Redis counters
- publish frontend push events