package ws

import (
	"sync"
)

// Hub maintains the set of active WebSocket clients keyed by bot user ID.
type Hub struct {
	mu      sync.RWMutex
	clients map[int64]map[*Client]struct{}
}

// NewHub creates a new Hub.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[int64]map[*Client]struct{}),
	}
}

// Register adds a client for the given bot user ID.
func (h *Hub) Register(userID int64, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*Client]struct{})
	}
	h.clients[userID][c] = struct{}{}
}

// Unregister removes a client.
func (h *Hub) Unregister(userID int64, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, userID)
		}
	}
}

// Send delivers a message to all clients for the given user ID.
// Returns the number of clients that received the message.
func (h *Hub) Send(userID int64, data []byte) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	set := h.clients[userID]
	sent := 0
	for c := range set {
		select {
		case c.send <- data:
			sent++
		default:
			// Drop message if client buffer is full.
		}
	}
	return sent
}
