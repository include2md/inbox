package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEventEnvelope_Unmarshal(t *testing.T) {
	payload := []byte(`{
		"context":{"id":"evt_001","actor":"billing-service"},
		"dataschema":"inbox.message.inserted.v1",
		"data":{"before":null,"after":{"messageId":"msg_001","userId":"u123","title":"Payment Failed","description":"Order payment failed","category":"billing","box":"primary","status":"unread","isDeleted":false,"createdAt":"2026-03-13T10:00:00Z"}},
		"source":"billing-service",
		"time":"2026-03-13T10:00:00Z",
		"specversion":"1.0",
		"type":"TW.XX.inbox.message.inserted",
		"namespace":"TW.XX"
	}`)

	var evt EventEnvelope
	if err := json.Unmarshal(payload, &evt); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if evt.Type != "TW.XX.inbox.message.inserted" {
		t.Fatalf("unexpected type: %s", evt.Type)
	}
	if evt.Data.After.MessageID != "msg_001" {
		t.Fatalf("unexpected message id: %s", evt.Data.After.MessageID)
	}
}

func TestCommandReply_Marshal(t *testing.T) {
	r := Reply{OK: true, Code: "OK", Message: "success", Data: map[string]any{"id": "msg_001"}}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if len(b) == 0 {
		t.Fatal("empty payload")
	}
}

func TestReadDeleteCommands(t *testing.T) {
	read := ReadCommand{UserID: "u1", MessageID: "m1"}
	if read.UserID == "" || read.MessageID == "" {
		t.Fatalf("invalid read command: %#v", read)
	}
	deleteCmd := DeleteCommand{UserID: "u1", MessageID: "m1", At: time.Now().UTC()}
	if deleteCmd.MessageID == "" {
		t.Fatalf("invalid delete command: %#v", deleteCmd)
	}
}
