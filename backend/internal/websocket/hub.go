package websocket

import (
	"context"
	"encoding/json"
)

type Hub struct {
	register   chan *Client
	unregister chan *Client
	outbound   chan outboundMessage
	clients    map[string]map[*Client]bool
}

type outboundMessage struct {
	userIDs []string
	payload []byte
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		outbound:   make(chan outboundMessage, 64),
		clients:    map[string]map[*Client]bool{},
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for _, userClients := range h.clients {
				for client := range userClients {
					close(client.send)
				}
			}
			return
		case client := <-h.register:
			if h.clients[client.userID] == nil {
				h.clients[client.userID] = map[*Client]bool{}
			}
			h.clients[client.userID][client] = true
		case client := <-h.unregister:
			if userClients, ok := h.clients[client.userID]; ok {
				if _, ok := userClients[client]; ok {
					delete(userClients, client)
					close(client.send)
				}
				if len(userClients) == 0 {
					delete(h.clients, client.userID)
				}
			}
		case message := <-h.outbound:
			for _, userID := range message.userIDs {
				for client := range h.clients[userID] {
					select {
					case client.send <- message.payload:
					default:
						delete(h.clients[userID], client)
						close(client.send)
					}
				}
			}
		}
	}
}

func (h *Hub) SendToUsers(userIDs []string, event any) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.outbound <- outboundMessage{
		userIDs: userIDs,
		payload: payload,
	}
}
