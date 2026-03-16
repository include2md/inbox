# Inbox Service – Event Schema (Phase 1)

## Event Envelope
All events follow a common structure.

{
  "context": {
    "id": "evt_001",
    "actor": "billing-service"
  },
  "dataschema": "inbox.message.inserted.v1",
  "data": {
    "before": null,
    "after": {}
  },
  "source": "billing-service",
  "time": "2026-03-13T10:00:00Z",
  "specversion": "1.0",
  "type": "TW.XX.inbox.message.inserted",
  "namespace": "TW.XX"
}

## Inbox Message Model
{
  "messageId": "msg_001",
  "userId": "u123",
  "title": "Payment Failed",
  "description": "Order payment failed",
  "category": "billing",
  "box": "primary",
  "status": "unread",
  "isDeleted": false,
  "createdAt": "2026-03-13T10:00:00Z"
}