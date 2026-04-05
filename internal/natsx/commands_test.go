package natsx

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"inbox/internal/domain"
)

type fakeRepo struct {
	list []domain.Message
	one  *domain.Message
}

func (f *fakeRepo) UpsertInserted(context.Context, domain.Message) (bool, error) { return true, nil }
func (f *fakeRepo) ListByUser(context.Context, string, int) ([]domain.Message, error) {
	return f.list, nil
}
func (f *fakeRepo) GetByUserMessage(context.Context, string, string) (*domain.Message, error) {
	return f.one, nil
}
func (f *fakeRepo) MarkRead(context.Context, string, string, time.Time) (bool, *domain.Message, error) {
	if f.one == nil {
		return false, nil, nil
	}
	m := *f.one
	if m.Status == "read" {
		return false, &m, nil
	}
	m.Status = "read"
	f.one = &m
	return true, &m, nil
}
func (f *fakeRepo) SoftDelete(context.Context, string, string, time.Time) (bool, *domain.Message, error) {
	if f.one == nil {
		return false, nil, nil
	}
	m := *f.one
	m.IsDeleted = true
	return true, &m, nil
}
func (f *fakeRepo) CountUnread(context.Context, string) (int64, error) { return 0, nil }

type fakeCache struct{ v int64 }

func (f *fakeCache) Get(context.Context, string) (int64, error)  { return f.v, nil }
func (f *fakeCache) Incr(context.Context, string) (int64, error) { f.v++; return f.v, nil }
func (f *fakeCache) Decr(context.Context, string) (int64, error) { f.v--; return f.v, nil }
func (f *fakeCache) Set(context.Context, string, int64) error    { return nil }

type fakePub struct{ cnt int }

func (f *fakePub) PublishInserted(context.Context, domain.Message) error     { f.cnt++; return nil }
func (f *fakePub) PublishUpdated(context.Context, domain.Message) error      { f.cnt++; return nil }
func (f *fakePub) PublishDeleted(context.Context, domain.Message) error      { f.cnt++; return nil }
func (f *fakePub) PublishUnreadChanged(context.Context, string, int64) error { f.cnt++; return nil }

type fakeCommandEventPub struct {
	subject string
	event   domain.EventEnvelope
}

func (f *fakeCommandEventPub) PublishInboxInserted(ctx context.Context, evt domain.EventEnvelope) error {
	_ = ctx
	f.subject = evt.Type
	f.event = evt
	return nil
}

func TestCommands_HandleListReadDelete(t *testing.T) {
	repo := &fakeRepo{list: []domain.Message{{MessageID: "m1", UserID: "u1", Status: "unread"}}, one: &domain.Message{MessageID: "m1", UserID: "u1", Status: "unread"}}
	cache := &fakeCache{v: 1}
	pub := &fakePub{}
	h := NewCommandHandler(Deps{Repo: repo, Cache: cache, Publisher: pub, Namespace: "TW.XX"})

	listReply := h.handleList(t.Context(), []byte(`{"userId":"u1"}`))
	if !listReply.OK {
		t.Fatalf("list not ok: %#v", listReply)
	}
	readReply := h.handleRead(t.Context(), []byte(`{"userId":"u1","messageId":"m1"}`))
	if !readReply.OK {
		t.Fatalf("read not ok: %#v", readReply)
	}
	deleteReply := h.handleDelete(t.Context(), []byte(`{"userId":"u1","messageId":"m1"}`))
	if !deleteReply.OK {
		t.Fatalf("delete not ok: %#v", deleteReply)
	}
	if pub.cnt == 0 {
		t.Fatal("expected publish calls")
	}

	b, _ := json.Marshal(readReply)
	if len(b) == 0 {
		t.Fatal("empty reply")
	}
}

func TestCommands_HandleCreate(t *testing.T) {
	repo := &fakeRepo{}
	cache := &fakeCache{v: 0}
	pub := &fakePub{}
	commandEventPub := &fakeCommandEventPub{}
	h := NewCommandHandler(Deps{
		Repo:             repo,
		Cache:            cache,
		Publisher:        pub,
		CommandPublisher: commandEventPub,
		Namespace:        "TW.XX",
	})

	reply := h.handleCreate(t.Context(), []byte(`{"userId":"u1","messageId":"m2","title":"hello","description":"world","category":"billing","box":"primary"}`))
	if !reply.OK {
		t.Fatalf("create not ok: %#v", reply)
	}
	if commandEventPub.subject != "TW.XX.inbox.message.inserted" {
		t.Fatalf("unexpected subject: %s", commandEventPub.subject)
	}
	if commandEventPub.event.Data.After.MessageID != "m2" || commandEventPub.event.Data.After.UserID != "u1" {
		t.Fatalf("unexpected event data: %#v", commandEventPub.event.Data.After)
	}
	if commandEventPub.event.Data.After.Status != "unread" {
		t.Fatalf("expected unread status, got %s", commandEventPub.event.Data.After.Status)
	}
}

func TestCommands_HandleRead_IdempotentWhenAlreadyRead(t *testing.T) {
	repo := &fakeRepo{one: &domain.Message{MessageID: "m1", UserID: "u1", Status: "unread"}}
	cache := &fakeCache{v: 1}
	pub := &fakePub{}
	h := NewCommandHandler(Deps{Repo: repo, Cache: cache, Publisher: pub, Namespace: "TW.XX"})

	first := h.handleRead(t.Context(), []byte(`{"userId":"u1","messageId":"m1"}`))
	if !first.OK {
		t.Fatalf("first read not ok: %#v", first)
	}
	second := h.handleRead(t.Context(), []byte(`{"userId":"u1","messageId":"m1"}`))
	if !second.OK {
		t.Fatalf("second read not ok: %#v", second)
	}

	if cache.v != 0 {
		t.Fatalf("expected unread decremented only once, got %d", cache.v)
	}
	if pub.cnt != 2 {
		t.Fatalf("expected publish only for first read (updated+unread), got %d", pub.cnt)
	}
}
