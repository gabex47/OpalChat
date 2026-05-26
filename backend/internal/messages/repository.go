package messages

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gabex47/OpalChat/backend/internal/users"
)

type Repository struct {
	db *pgxpool.Pool
}

type rowScanner interface {
	Scan(dest ...any) error
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetOrCreateDM(ctx context.Context, userID, otherUserID string) (Conversation, error) {
	var conversationID string
	err := r.db.QueryRow(ctx, `
SELECT cp1.conversation_id
FROM conversation_participants cp1
JOIN conversation_participants cp2 ON cp2.conversation_id = cp1.conversation_id
WHERE cp1.user_id = $1 AND cp2.user_id = $2
LIMIT 1
`, userID, otherUserID).Scan(&conversationID)
	if err == nil {
		return r.GetConversation(ctx, userID, conversationID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Conversation{}, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Conversation{}, err
	}
	defer tx.Rollback(ctx)

	conversationID = uuid.NewString()
	if _, err := tx.Exec(ctx, `INSERT INTO conversations (id) VALUES ($1)`, conversationID); err != nil {
		return Conversation{}, err
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO conversation_participants (conversation_id, user_id)
VALUES ($1, $2), ($1, $3)
`, conversationID, userID, otherUserID); err != nil {
		return Conversation{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Conversation{}, err
	}

	return r.GetConversation(ctx, userID, conversationID)
}

func (r *Repository) GetConversation(ctx context.Context, userID, conversationID string) (Conversation, error) {
	return scanConversation(r.db.QueryRow(ctx, conversationQuery()+`
WHERE c.id = $2 AND me.user_id = $1
ORDER BY COALESCE(lm.created_at, c.created_at) DESC
`, userID, conversationID))
}

func (r *Repository) ListConversations(ctx context.Context, userID string) ([]Conversation, error) {
	rows, err := r.db.Query(ctx, conversationQuery()+`
WHERE me.user_id = $1
ORDER BY COALESCE(lm.created_at, c.created_at) DESC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversations := make([]Conversation, 0)
	for rows.Next() {
		conversation, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		conversations = append(conversations, conversation)
	}

	return conversations, rows.Err()
}

func (r *Repository) ListMessages(ctx context.Context, userID, conversationID string, limit int) ([]Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	allowed, err := r.UserInConversation(ctx, userID, conversationID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrForbidden
	}

	rows, err := r.db.Query(ctx, `
SELECT id, conversation_id, sender_id, content, type, created_at
FROM (
	SELECT id, conversation_id, sender_id, content, type, created_at
	FROM messages
	WHERE conversation_id = $1
	ORDER BY created_at DESC
	LIMIT $2
) recent
ORDER BY created_at ASC
`, conversationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Message, 0)
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, message)
	}

	return result, rows.Err()
}

func (r *Repository) CreateMessage(ctx context.Context, userID, conversationID, content, messageType string) (Message, error) {
	allowed, err := r.UserInConversation(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	if !allowed {
		return Message{}, ErrForbidden
	}

	messageType = strings.TrimSpace(strings.ToLower(messageType))
	if messageType == "" {
		messageType = "text"
	}
	if messageType != "text" && messageType != "image" {
		return Message{}, ErrInvalid
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return Message{}, ErrInvalid
	}
	if len(content) > 4096 {
		return Message{}, ErrInvalid
	}

	return scanMessage(r.db.QueryRow(ctx, `
INSERT INTO messages (id, conversation_id, sender_id, content, type)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, conversation_id, sender_id, content, type, created_at
`, uuid.NewString(), conversationID, userID, content, messageType))
}

func (r *Repository) MarkRead(ctx context.Context, userID, conversationID, messageID string) error {
	allowed, err := r.UserInConversation(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}

	if strings.TrimSpace(messageID) != "" {
		_, err = r.db.Exec(ctx, `
INSERT INTO message_reads (message_id, conversation_id, user_id)
SELECT id, conversation_id, $3
FROM messages
WHERE id = $1 AND conversation_id = $2 AND sender_id <> $3
ON CONFLICT (message_id, user_id) DO UPDATE SET read_at = NOW()
`, messageID, conversationID, userID)
		return err
	}

	_, err = r.db.Exec(ctx, `
INSERT INTO message_reads (message_id, conversation_id, user_id)
SELECT id, conversation_id, $2
FROM messages
WHERE conversation_id = $1 AND sender_id <> $2
ON CONFLICT (message_id, user_id) DO UPDATE SET read_at = NOW()
`, conversationID, userID)
	return err
}

func (r *Repository) Participants(ctx context.Context, conversationID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `
SELECT user_id
FROM conversation_participants
WHERE conversation_id = $1
`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	participants := make([]string, 0, 2)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		participants = append(participants, userID)
	}

	return participants, rows.Err()
}

func (r *Repository) UserInConversation(ctx context.Context, userID, conversationID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
SELECT EXISTS(
	SELECT 1
	FROM conversation_participants
	WHERE user_id = $1 AND conversation_id = $2
)
`, userID, conversationID).Scan(&exists)
	return exists, err
}

func conversationQuery() string {
	return `
SELECT
	c.id,
	c.created_at,
	u.id,
	u.username,
	u.email,
	u.display_name,
	u.avatar_url,
	u.bio,
	u.created_at,
	lm.id,
	lm.sender_id,
	lm.content,
	lm.type,
	lm.created_at,
	(
		SELECT COUNT(*)
		FROM messages unread_message
		WHERE unread_message.conversation_id = c.id
			AND unread_message.sender_id <> $1
			AND NOT EXISTS (
				SELECT 1
				FROM message_reads mr
				WHERE mr.message_id = unread_message.id
					AND mr.user_id = $1
			)
	) AS unread_count
FROM conversations c
JOIN conversation_participants me ON me.conversation_id = c.id
JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> $1
JOIN users u ON u.id = other.user_id
LEFT JOIN LATERAL (
	SELECT id, sender_id, content, type, created_at
	FROM messages
	WHERE conversation_id = c.id
	ORDER BY created_at DESC
	LIMIT 1
) lm ON true
`
}

func scanConversation(row rowScanner) (Conversation, error) {
	var conversation Conversation
	var other users.User
	var otherEmail sql.NullString
	var lastID sql.NullString
	var lastSenderID sql.NullString
	var lastContent sql.NullString
	var lastType sql.NullString
	var lastCreatedAt sql.NullTime
	var unreadCount int64

	err := row.Scan(
		&conversation.ID,
		&conversation.CreatedAt,
		&other.ID,
		&other.Username,
		&otherEmail,
		&other.DisplayName,
		&other.AvatarURL,
		&other.Bio,
		&other.CreatedAt,
		&lastID,
		&lastSenderID,
		&lastContent,
		&lastType,
		&lastCreatedAt,
		&unreadCount,
	)
	if err != nil {
		return Conversation{}, err
	}

	if otherEmail.Valid {
		value := otherEmail.String
		other.Email = &value
	}

	conversation.OtherUser = other
	conversation.UnreadCount = int(unreadCount)

	if lastID.Valid {
		createdAt := time.Time{}
		if lastCreatedAt.Valid {
			createdAt = lastCreatedAt.Time
		}
		conversation.LastMessage = &Message{
			ID:             lastID.String,
			ConversationID: conversation.ID,
			SenderID:       lastSenderID.String,
			Content:        lastContent.String,
			Type:           lastType.String,
			CreatedAt:      createdAt,
		}
	}

	return conversation, nil
}

func scanMessage(row rowScanner) (Message, error) {
	var message Message
	err := row.Scan(
		&message.ID,
		&message.ConversationID,
		&message.SenderID,
		&message.Content,
		&message.Type,
		&message.CreatedAt,
	)
	return message, err
}
