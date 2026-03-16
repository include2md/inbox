package natsx

import (
	"context"
	"encoding/json"
	"fmt"

	"inbox/internal/domain"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	nc        *nats.Conn
	namespace string
}

func NewPublisher(nc *nats.Conn, namespace string) *Publisher {
	return &Publisher{nc: nc, namespace: namespace}
}

func (p *Publisher) publish(ctx context.Context, userID, suffix string, payload any) error {
	_ = ctx
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	subject := fmt.Sprintf("%s.user.%s.inbox.%s", p.namespace, userID, suffix)
	return p.nc.Publish(subject, b)
}

func (p *Publisher) PublishInserted(ctx context.Context, m domain.Message) error {
	return p.publish(ctx, m.UserID, "message.inserted", m)
}

func (p *Publisher) PublishUpdated(ctx context.Context, m domain.Message) error {
	return p.publish(ctx, m.UserID, "message.updated", m)
}

func (p *Publisher) PublishDeleted(ctx context.Context, m domain.Message) error {
	return p.publish(ctx, m.UserID, "message.deleted", m)
}

func (p *Publisher) PublishUnreadChanged(ctx context.Context, userID string, unread int64) error {
	return p.publish(ctx, userID, "unread.changed", map[string]any{"userId": userID, "unread": unread})
}
