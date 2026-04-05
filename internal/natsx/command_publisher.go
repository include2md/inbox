package natsx

import (
	"context"
	"encoding/json"

	"inbox/internal/domain"

	"github.com/nats-io/nats.go"
)

type NATSCommandPublisher struct {
	nc *nats.Conn
}

func NewCommandPublisher(nc *nats.Conn) *NATSCommandPublisher {
	return &NATSCommandPublisher{nc: nc}
}

func (p *NATSCommandPublisher) PublishInboxInserted(ctx context.Context, evt domain.EventEnvelope) error {
	_ = ctx
	b, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	return p.nc.Publish(evt.Type, b)
}
