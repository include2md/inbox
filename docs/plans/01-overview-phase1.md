# Inbox Service – Phase 1 Overview

## System Purpose
The Inbox service provides a unified message inbox for users. Messages may come from multiple services (billing, order, notification, approval, system alerts).

The service stores messages and exposes them to frontend clients via NATS and WebSocket subscriptions.

## Technology Stack
- Go
- NATS Core (request/reply)
- NATS JetStream (event persistence)
- MongoDB (primary storage)
- Redis / Valkey (derived state such as unread counters)
- NATS WebSocket (frontend connection)

## Phase 1 Goals
1. Receive external messages
2. Store inbox messages
3. Query inbox list
4. Query single message
5. Mark message as read
6. Soft delete message
7. Send real‑time updates to frontend

## Design Principles
- Event driven architecture
- Minimal Phase 1 complexity
- Soft delete instead of hard delete
- Request/reply for queries
- Pub/Sub for events