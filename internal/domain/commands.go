package domain

import "time"

type ListCommand struct {
	UserID string `json:"userId"`
	Limit  int    `json:"limit,omitempty"`
}

type GetCommand struct {
	UserID    string `json:"userId"`
	MessageID string `json:"messageId"`
}

type ReadCommand struct {
	UserID    string    `json:"userId"`
	MessageID string    `json:"messageId"`
	At        time.Time `json:"at,omitempty"`
}

type DeleteCommand struct {
	UserID    string    `json:"userId"`
	MessageID string    `json:"messageId"`
	At        time.Time `json:"at,omitempty"`
}

type CreateCommand struct {
	UserID      string    `json:"userId"`
	MessageID   string    `json:"messageId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Box         string    `json:"box"`
	CreatedAt   time.Time `json:"createdAt,omitempty"`
}
