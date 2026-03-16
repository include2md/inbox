package natsx

import (
	"fmt"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats-server/v2/server"

	"inbox/internal/domain"
)

func runNATSTestServer(t *testing.T) (*server.Server, string) {
	t.Helper()
	opts := &server.Options{Host: "127.0.0.1", Port: -1, NoLog: true, NoSigs: true}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("new nats server: %v", err)
	}
	go s.Start()
	if !s.ReadyForConnections(5e9) {
		t.Fatal("nats server not ready")
	}
	addr := fmt.Sprintf("nats://%s", s.Addr().String())
	return s, addr
}

func TestPublisher_Subjects(t *testing.T) {
	s, url := runNATSTestServer(t)
	defer s.Shutdown()

	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer nc.Close()

	sub, err := nc.SubscribeSync("TW.XX.user.u1.inbox.>")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}

	p := NewPublisher(nc, "TW.XX")
	if err := p.PublishInserted(t.Context(), domain.Message{UserID: "u1", MessageID: "m1"}); err != nil {
		t.Fatalf("publish inserted: %v", err)
	}
	msg, err := sub.NextMsg(2e9)
	if err != nil {
		t.Fatalf("next msg: %v", err)
	}
	if msg.Subject != "TW.XX.user.u1.inbox.message.inserted" {
		t.Fatalf("unexpected subject: %s", msg.Subject)
	}
}
