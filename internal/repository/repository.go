package repository

import (
	"context"
	"time"

	"inbox/internal/domain"
)

type InboxRepository interface {
	UpsertInserted(ctx context.Context, msg domain.Message) (changed bool, err error)
	ListByUser(ctx context.Context, userID string, limit int) ([]domain.Message, error)
	GetByUserMessage(ctx context.Context, userID, messageID string) (*domain.Message, error)
	MarkRead(ctx context.Context, userID, messageID string, at time.Time) (changed bool, msg *domain.Message, err error)
	SoftDelete(ctx context.Context, userID, messageID string, at time.Time) (changed bool, msg *domain.Message, err error)
	CountUnread(ctx context.Context, userID string) (int64, error)
}
