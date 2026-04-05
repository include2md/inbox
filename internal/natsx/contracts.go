package natsx

import (
	"context"

	"inbox/internal/cache"
	"inbox/internal/domain"
	"inbox/internal/repository"
)

type EventPublisher interface {
	PublishInserted(ctx context.Context, m domain.Message) error
	PublishUpdated(ctx context.Context, m domain.Message) error
	PublishDeleted(ctx context.Context, m domain.Message) error
	PublishUnreadChanged(ctx context.Context, userID string, unread int64) error
}

type CommandPublisher interface {
	PublishInboxInserted(ctx context.Context, evt domain.EventEnvelope) error
}

type Deps struct {
	Repo             repository.InboxRepository
	Cache            cache.UnreadCache
	Publisher        EventPublisher
	CommandPublisher CommandPublisher
	Namespace        string
}
