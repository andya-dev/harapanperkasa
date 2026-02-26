package model

import (
	"encoding/json"
	"time"
)

type Notification struct {
	ID        string          `db:"id"         json:"id"`
	UserID    string          `db:"user_id"    json:"user_id"`
	Type      string          `db:"type"       json:"type"`
	Title     string          `db:"title"      json:"title"`
	Message   string          `db:"message"    json:"message"`
	Data      json.RawMessage `db:"data"      json:"data"` // <-- change this
	SenderID  *string         `db:"sender_id"  json:"sender_id,omitempty"`
	IsRead    bool            `db:"is_read"    json:"is_read"`
	CreatedAt time.Time       `db:"created_at" json:"created_at"`
}
