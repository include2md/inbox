package integration

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestPhase1ListCommandE2E(t *testing.T) {
	if os.Getenv("RUN_E2E") != "1" {
		t.Skip("set RUN_E2E=1 to run e2e")
	}

	natsURL := os.Getenv("INBOX_NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}
	nc, err := nats.Connect(natsURL)
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	defer nc.Close()

	req := map[string]any{"userId": "u-e2e", "limit": 10}
	b, _ := json.Marshal(req)
	msg, err := nc.Request("TW.XX.inbox.command.list", b, 3*time.Second)
	if err != nil {
		t.Fatalf("request list: %v", err)
	}

	var reply struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(msg.Data, &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if !reply.OK {
		t.Fatalf("unexpected reply: %s", string(msg.Data))
	}
}
