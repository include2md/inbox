package natsx

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"inbox/internal/domain"

	"github.com/nats-io/nats.go"
)

type CommandHandler struct {
	deps Deps
}

func NewCommandHandler(deps Deps) *CommandHandler {
	return &CommandHandler{deps: deps}
}

func (h *CommandHandler) Subscribe(nc *nats.Conn) error {
	handlers := map[string]func(context.Context, []byte) domain.Reply{
		h.deps.Namespace + ".inbox.command.list":   h.handleList,
		h.deps.Namespace + ".inbox.command.get":    h.handleGet,
		h.deps.Namespace + ".inbox.command.read":   h.handleRead,
		h.deps.Namespace + ".inbox.command.delete": h.handleDelete,
	}
	for subject, fn := range handlers {
		_, err := nc.Subscribe(subject, func(msg *nats.Msg) {
			r := fn(context.Background(), msg.Data)
			b, _ := json.Marshal(r)
			if msg.Reply != "" {
				_ = nc.Publish(msg.Reply, b)
			}
		})
		if err != nil {
			return err
		}
	}
	return nc.Flush()
}

func (h *CommandHandler) handleList(ctx context.Context, b []byte) domain.Reply {
	var cmd domain.ListCommand
	if err := json.Unmarshal(b, &cmd); err != nil {
		return fail("BAD_REQUEST", err)
	}
	items, err := h.deps.Repo.ListByUser(ctx, cmd.UserID, cmd.Limit)
	if err != nil {
		return fail("INTERNAL", err)
	}
	unread, err := h.deps.Cache.Get(ctx, cmd.UserID)
	if err != nil {
		if unread, err = h.deps.Repo.CountUnread(ctx, cmd.UserID); err == nil {
			_ = h.deps.Cache.Set(ctx, cmd.UserID, unread)
		}
	}
	return domain.Reply{OK: true, Code: "OK", Message: "success", Data: map[string]any{"items": items, "unread": unread}}
}

func (h *CommandHandler) handleGet(ctx context.Context, b []byte) domain.Reply {
	var cmd domain.GetCommand
	if err := json.Unmarshal(b, &cmd); err != nil {
		return fail("BAD_REQUEST", err)
	}
	msg, err := h.deps.Repo.GetByUserMessage(ctx, cmd.UserID, cmd.MessageID)
	if err != nil {
		return fail("INTERNAL", err)
	}
	if msg == nil {
		return domain.Reply{OK: false, Code: "NOT_FOUND", Message: "message not found"}
	}
	return domain.Reply{OK: true, Code: "OK", Message: "success", Data: msg}
}

func (h *CommandHandler) handleRead(ctx context.Context, b []byte) domain.Reply {
	var cmd domain.ReadCommand
	if err := json.Unmarshal(b, &cmd); err != nil {
		return fail("BAD_REQUEST", err)
	}
	changed, msg, err := h.deps.Repo.MarkRead(ctx, cmd.UserID, cmd.MessageID, pickTime(cmd.At))
	if err != nil {
		return fail("INTERNAL", err)
	}
	if msg == nil {
		return domain.Reply{OK: false, Code: "NOT_FOUND", Message: "message not found"}
	}
	if changed {
		_, _ = h.deps.Cache.Decr(ctx, cmd.UserID)
		unread, e := h.deps.Cache.Get(ctx, cmd.UserID)
		if e == nil {
			_ = h.deps.Publisher.PublishUpdated(ctx, *msg)
			_ = h.deps.Publisher.PublishUnreadChanged(ctx, cmd.UserID, unread)
		}
	}
	return domain.Reply{OK: true, Code: "OK", Message: "success", Data: msg}
}

func (h *CommandHandler) handleDelete(ctx context.Context, b []byte) domain.Reply {
	var cmd domain.DeleteCommand
	if err := json.Unmarshal(b, &cmd); err != nil {
		return fail("BAD_REQUEST", err)
	}
	changed, msg, err := h.deps.Repo.SoftDelete(ctx, cmd.UserID, cmd.MessageID, pickTime(cmd.At))
	if err != nil {
		return fail("INTERNAL", err)
	}
	if msg == nil {
		return domain.Reply{OK: false, Code: "NOT_FOUND", Message: "message not found"}
	}
	if changed {
		if msg.Status == "unread" {
			_, _ = h.deps.Cache.Decr(ctx, cmd.UserID)
		}
		unread, e := h.deps.Cache.Get(ctx, cmd.UserID)
		if e == nil {
			_ = h.deps.Publisher.PublishDeleted(ctx, *msg)
			_ = h.deps.Publisher.PublishUnreadChanged(ctx, cmd.UserID, unread)
		}
	}
	return domain.Reply{OK: true, Code: "OK", Message: "success", Data: msg}
}

func pickTime(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t
}

func fail(code string, err error) domain.Reply {
	msg := "internal error"
	if code == "BAD_REQUEST" {
		msg = "bad request"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		code = "TIMEOUT"
		msg = "timeout"
	}
	return domain.Reply{OK: false, Code: code, Message: msg}
}
