package messages

import (
	"errors"
	"time"

	"github.com/gabex47/OpalChat/backend/internal/users"
)

var (
	ErrForbidden = errors.New("conversation access denied")
	ErrInvalid   = errors.New("invalid message")
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	SenderID       string    `json:"sender_id"`
	Content        string    `json:"content"`
	Type           string    `json:"type"`
	CreatedAt      time.Time `json:"created_at"`
}

type Conversation struct {
	ID          string      `json:"id"`
	CreatedAt   time.Time   `json:"created_at"`
	OtherUser   users.User  `json:"other_user"`
	LastMessage *Message    `json:"last_message,omitempty"`
	UnreadCount int         `json:"unread_count"`
}
