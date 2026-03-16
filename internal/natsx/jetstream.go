package natsx

import (
	"github.com/nats-io/nats.go"
)

func EnsureStream(js nats.JetStreamContext, namespace string) error {
	_, err := js.AddStream(&nats.StreamConfig{
		Name:     "inbox-stream",
		// Keep command subjects out of stream; request/reply with Reply subject
		// would otherwise receive JetStream PubAck payloads.
		Subjects:  []string{namespace + ".inbox.message.>"},
		Storage:  nats.FileStorage,
		Retention: nats.LimitsPolicy,
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		return err
	}
	_, err = js.AddConsumer("inbox-stream", &nats.ConsumerConfig{
		Durable:       "inbox-connector",
		AckPolicy:     nats.AckExplicitPolicy,
		DeliverPolicy: nats.DeliverAllPolicy,
	})
	if err != nil && err != nats.ErrConsumerNameAlreadyInUse {
		return err
	}
	return nil
}
