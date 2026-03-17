package mongo

import (
	"context"
	"errors"
	"time"

	"inbox/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	col *mongo.Collection
}

func NewRepository(col *mongo.Collection) *Repository {
	return &Repository{col: col}
}

func (r *Repository) UpsertInserted(ctx context.Context, msg domain.Message) (bool, error) {
	now := time.Now().UTC()
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = now
	}
	msg.UpdatedAt = now

	filter := bson.M{"message_id": msg.MessageID}
	update := bson.M{
		"$set": bson.M{
			"user_id":     msg.UserID,
			"title":       msg.Title,
			"description": msg.Description,
			"category":    msg.Category,
			"box":         msg.Box,
			"status":      msg.Status,
			"is_deleted":  false,
			"updated_at":  msg.UpdatedAt,
		},
		"$setOnInsert": bson.M{
			"message_id": msg.MessageID,
			"created_at": msg.CreatedAt,
		},
	}

	res, err := r.col.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	if err != nil {
		return false, err
	}
	return res.UpsertedCount > 0 || res.ModifiedCount > 0, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID string, limit int) ([]domain.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cur, err := r.col.Find(ctx, bson.M{"user_id": userID, "is_deleted": false}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []domain.Message
	for cur.Next(ctx) {
		var m domain.Message
		if err := cur.Decode(&m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, cur.Err()
}

func (r *Repository) GetByUserMessage(ctx context.Context, userID, messageID string) (*domain.Message, error) {
	var m domain.Message
	err := r.col.FindOne(ctx, bson.M{"user_id": userID, "message_id": messageID, "is_deleted": false}).Decode(&m)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) MarkRead(ctx context.Context, userID, messageID string, at time.Time) (bool, *domain.Message, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	filter := markReadFilter(userID, messageID)
	update := bson.M{"$set": bson.M{"status": "read", "read_at": at, "updated_at": at}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var m domain.Message
	err := r.col.FindOneAndUpdate(ctx, filter, update, opts).Decode(&m)
	if errors.Is(err, mongo.ErrNoDocuments) {
		msg, getErr := r.GetByUserMessage(ctx, userID, messageID)
		return false, msg, getErr
	}
	if err != nil {
		return false, nil, err
	}
	return true, &m, nil
}

func markReadFilter(userID, messageID string) bson.M {
	return bson.M{
		"user_id":    userID,
		"message_id": messageID,
		"is_deleted": false,
		"status":     "unread",
	}
}

func (r *Repository) SoftDelete(ctx context.Context, userID, messageID string, at time.Time) (bool, *domain.Message, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	filter := bson.M{"user_id": userID, "message_id": messageID, "is_deleted": false}
	update := bson.M{"$set": bson.M{"is_deleted": true, "deleted_at": at, "updated_at": at}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var m domain.Message
	err := r.col.FindOneAndUpdate(ctx, filter, update, opts).Decode(&m)
	if errors.Is(err, mongo.ErrNoDocuments) {
		msg, getErr := r.GetByUserMessage(ctx, userID, messageID)
		return false, msg, getErr
	}
	if err != nil {
		return false, nil, err
	}
	return true, &m, nil
}

func (r *Repository) CountUnread(ctx context.Context, userID string) (int64, error) {
	return r.col.CountDocuments(ctx, bson.M{"user_id": userID, "is_deleted": false, "status": "unread"})
}
