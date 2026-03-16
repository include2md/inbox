package natsx

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"inbox/internal/domain"

	"github.com/nats-io/nats.go"
)

type EventConsumer struct {
	deps Deps
}

func NewEventConsumer(deps Deps) *EventConsumer {
	return &EventConsumer{deps: deps}
}

func (c *EventConsumer) ProcessEvent(ctx context.Context, payload []byte) (ack bool, err error) {
	var evt domain.EventEnvelope
	if err := json.Unmarshal(payload, &evt); err != nil {
		return true, nil
	}

	msg := evt.Data.After
	if msg.UserID == "" || msg.MessageID == "" {
		return true, nil
	}

	switch {
	case strings.HasSuffix(evt.Type, ".inserted"):
		_, err = c.deps.Repo.UpsertInserted(ctx, msg)
		if err != nil {
			return false, err
		}
		if msg.Status == "unread" {
			_, _ = c.deps.Cache.Incr(ctx, msg.UserID)
		}
		_ = c.deps.Publisher.PublishInserted(ctx, msg)
		if unread, e := c.deps.Cache.Get(ctx, msg.UserID); e == nil {
			_ = c.deps.Publisher.PublishUnreadChanged(ctx, msg.UserID, unread)
		}
		return true, nil
	case strings.HasSuffix(evt.Type, ".read"):
		changed, updated, err := c.deps.Repo.MarkRead(ctx, msg.UserID, msg.MessageID, evt.Time)
		if err != nil {
			return false, err
		}
		if changed {
			_, _ = c.deps.Cache.Decr(ctx, msg.UserID)
			if updated != nil {
				_ = c.deps.Publisher.PublishUpdated(ctx, *updated)
			}
			if unread, e := c.deps.Cache.Get(ctx, msg.UserID); e == nil {
				_ = c.deps.Publisher.PublishUnreadChanged(ctx, msg.UserID, unread)
			}
		}
		return true, nil
	case strings.HasSuffix(evt.Type, ".deleted"):
		changed, deleted, err := c.deps.Repo.SoftDelete(ctx, msg.UserID, msg.MessageID, evt.Time)
		if err != nil {
			return false, err
		}
		if changed {
			if msg.Status == "unread" {
				_, _ = c.deps.Cache.Decr(ctx, msg.UserID)
			}
			if deleted != nil {
				_ = c.deps.Publisher.PublishDeleted(ctx, *deleted)
			}
			if unread, e := c.deps.Cache.Get(ctx, msg.UserID); e == nil {
				_ = c.deps.Publisher.PublishUnreadChanged(ctx, msg.UserID, unread)
			}
		}
		return true, nil
	default:
		return true, nil
	}
}

func (c *EventConsumer) Subscribe(js nats.JetStreamContext) error {
	sub, err := js.PullSubscribe(c.deps.Namespace+".inbox.message.*", "inbox-connector", nats.BindStream("inbox-stream"))
	if err != nil {
		return err
	}
	go func() {
		for {
			msgs, e := sub.Fetch(10)
			if e != nil {
				if errors.Is(e, nats.ErrTimeout) {
					continue
				}
				continue
			}
			for _, m := range msgs {
				ack, pe := c.ProcessEvent(context.Background(), m.Data)
				if pe != nil {
					if ack {
						_ = m.Ack()
					}
					continue
				}
				if ack {
					_ = m.Ack()
				}
			}
		}
	}()
	return nil
}
