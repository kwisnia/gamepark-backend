package websocket

import "sync"

type Hub struct {
	mu sync.RWMutex

	// Registered clients per userID (supports multiple concurrent tabs/connections).
	clients map[uint]map[*Client]struct{}

	// Outbound messages targeted to a user's active connections.
	Send chan *Message

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}

type Message struct {
	SenderID   uint
	ReceiverID uint
	Data       []byte
}

func newHub() *Hub {
	return &Hub{
		Send:       make(chan *Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[uint]map[*Client]struct{}),
	}
}

func (h *Hub) removeClientLocked(client *Client) {
	userClients, ok := h.clients[client.userID]
	if !ok {
		return
	}
	if _, exists := userClients[client]; !exists {
		return
	}
	delete(userClients, client)
	if len(userClients) == 0 {
		delete(h.clients, client.userID)
	}
	close(client.send)
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.userID] == nil {
				h.clients[client.userID] = make(map[*Client]struct{})
			}
			h.clients[client.userID][client] = struct{}{}
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			h.removeClientLocked(client)
			h.mu.Unlock()

		case message := <-h.Send:
			h.mu.Lock()
			userClients := h.clients[message.ReceiverID]
			for client := range userClients {
				select {
				case client.send <- message.Data:
				default:
					h.removeClientLocked(client)
				}
			}
			h.mu.Unlock()
		}
	}
}

// ConnectionCount returns the total number of active WebSocket connections.
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	total := 0
	for _, userClients := range h.clients {
		total += len(userClients)
	}
	return total
}
