package domain

import "time"

type Message struct {
	MessageID   string     `json:"messageId" bson:"message_id"`
	UserID      string     `json:"userId" bson:"user_id"`
	Title       string     `json:"title" bson:"title"`
	Description string     `json:"description" bson:"description"`
	Category    string     `json:"category" bson:"category"`
	Box         string     `json:"box" bson:"box"`
	Status      string     `json:"status" bson:"status"`
	IsDeleted   bool       `json:"isDeleted" bson:"is_deleted"`
	CreatedAt   time.Time  `json:"createdAt" bson:"created_at"`
	UpdatedAt   time.Time  `json:"updatedAt,omitempty" bson:"updated_at,omitempty"`
	ReadAt      *time.Time `json:"readAt,omitempty" bson:"read_at,omitempty"`
	DeletedAt   *time.Time `json:"deletedAt,omitempty" bson:"deleted_at,omitempty"`
}
