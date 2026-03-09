package realtime

import (
	"log"
	"sync"
	"time"
)

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type Client struct {
	ID       string
	TenantID string
	UserID   string
	Conn     *Connection
	Send     chan Message
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			// Need write lock because we may delete from the map
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(message Message) {
	h.broadcast <- message
}

// safeSend attempts a non-blocking send; returns false if channel is full or closed.
func safeSend(c *Client, msg Message) (sent bool) {
	defer func() {
		if recover() != nil {
			// Channel was closed between snapshot and send — safe to ignore
			sent = false
		}
	}()
	select {
	case c.Send <- msg:
		return true
	default:
		return false
	}
}

func (h *Hub) BroadcastToTenant(tenantID string, message Message) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		if client.TenantID == tenantID {
			clients = append(clients, client)
		}
	}
	h.mu.RUnlock()

	log.Printf("Broadcasting to tenant %s: %d clients connected, message type: %s", tenantID, len(clients), message.Type)

	for _, client := range clients {
		if safeSend(client, message) {
			log.Printf("Message sent to client %s", client.ID)
			continue
		}
		// Channel full or closed — try with timeout in goroutine
		log.Printf("Channel full for client %s, using goroutine", client.ID)
		go func(c *Client, msg Message) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered panic sending to client %s: %v", c.ID, r)
				}
			}()
			select {
			case c.Send <- msg:
				log.Printf("Message sent to client %s via goroutine", c.ID)
			case <-time.After(5 * time.Second):
				log.Printf("Timeout sending to client %s", c.ID)
			}
		}(client, message)
	}
}

func (h *Hub) BroadcastToUser(userID string, message Message) {
	// Need write lock because we may delete from the map
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		if client.UserID == userID {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
}
