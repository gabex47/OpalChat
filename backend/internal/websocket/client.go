package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	gwebsocket "github.com/gorilla/websocket"

	"github.com/gabex47/OpalChat/backend/internal/auth"
	"github.com/gabex47/OpalChat/backend/internal/messages"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 8192
)

var upgrader = gwebsocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub    *Hub
	repo   *messages.Repository
	userID string
	conn   *gwebsocket.Conn
	send   chan []byte
}

type incomingEvent struct {
	Type           string `json:"type"`
	ClientID       string `json:"client_id"`
	ConversationID string `json:"conversation_id"`
	Content        string `json:"content"`
	MessageType    string `json:"message_type"`
	MessageID      string `json:"message_id"`
}

type outgoingEvent struct {
	Type           string            `json:"type"`
	ClientID       string            `json:"client_id,omitempty"`
	ConversationID string            `json:"conversation_id,omitempty"`
	MessageID      string            `json:"message_id,omitempty"`
	ReaderID       string            `json:"reader_id,omitempty"`
	Message        *messages.Message `json:"message,omitempty"`
	Error          string            `json:"error,omitempty"`
}

func Serve(hub *Hub, authService *auth.Service, repo *messages.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken := strings.TrimSpace(c.Query("token"))
		claims, err := authService.AuthenticateToken(c.Request.Context(), rawToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &Client{
			hub:    hub,
			repo:   repo,
			userID: claims.Subject,
			conn:   conn,
			send:   make(chan []byte, 32),
		}

		client.hub.register <- client

		go client.writePump()
		go client.readPump()
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, payload, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		c.handle(payload)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(gwebsocket.CloseMessage, []byte{})
				return
			}

			writer, err := c.conn.NextWriter(gwebsocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = writer.Write(payload)
			if err := writer.Close(); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(gwebsocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handle(payload []byte) {
	var event incomingEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		c.sendError("", "invalid websocket event")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch event.Type {
	case "message.send":
		messageType := event.MessageType
		if messageType == "" {
			messageType = "text"
		}
		message, err := c.repo.CreateMessage(ctx, c.userID, event.ConversationID, event.Content, messageType)
		if err != nil {
			c.sendError(event.ClientID, "could not send message")
			return
		}

		participants, err := c.repo.Participants(ctx, event.ConversationID)
		if err != nil {
			c.sendError(event.ClientID, "could not deliver message")
			return
		}

		c.hub.SendToUsers(participants, outgoingEvent{
			Type:     "message.created",
			ClientID: event.ClientID,
			Message:  &message,
		})
	case "message.read":
		if err := c.repo.MarkRead(ctx, c.userID, event.ConversationID, event.MessageID); err != nil {
			c.sendError(event.ClientID, "could not mark read")
			return
		}

		participants, err := c.repo.Participants(ctx, event.ConversationID)
		if err != nil {
			return
		}

		c.hub.SendToUsers(participants, outgoingEvent{
			Type:           "message.read",
			ConversationID: event.ConversationID,
			MessageID:      event.MessageID,
			ReaderID:       c.userID,
		})
	default:
		c.sendError(event.ClientID, "unknown websocket event")
	}
}

func (c *Client) sendError(clientID, message string) {
	payload, err := json.Marshal(outgoingEvent{
		Type:     "error",
		ClientID: clientID,
		Error:    message,
	})
	if err != nil {
		return
	}

	select {
	case c.send <- payload:
	default:
	}
}
