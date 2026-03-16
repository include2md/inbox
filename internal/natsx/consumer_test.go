package natsx

import (
	"testing"

	"inbox/internal/domain"
)

func TestConsumer_ProcessEventInserted(t *testing.T) {
	repo := &fakeRepo{}
	cache := &fakeCache{}
	pub := &fakePub{}
	c := NewEventConsumer(Deps{Repo: repo, Cache: cache, Publisher: pub, Namespace: "TW.XX"})

	payload := []byte(`{"type":"TW.XX.inbox.message.inserted","time":"2026-03-13T10:00:00Z","data":{"after":{"messageId":"m1","userId":"u1","status":"unread"}}}`)
	ack, err := c.ProcessEvent(t.Context(), payload)
	if err != nil {
		t.Fatalf("process event: %v", err)
	}
	if !ack {
		t.Fatal("expected ack")
	}
	if pub.cnt == 0 {
		t.Fatal("expected publish calls")
	}
}

func TestConsumer_InvalidPayloadAck(t *testing.T) {
	c := NewEventConsumer(Deps{Repo: &fakeRepo{}, Cache: &fakeCache{}, Publisher: &fakePub{}, Namespace: "TW.XX"})
	ack, err := c.ProcessEvent(t.Context(), []byte("bad-json"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !ack {
		t.Fatal("expected ack for invalid payload")
	}
}

var _ = domain.Message{}
