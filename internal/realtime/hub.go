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
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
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

func (h *Hub) BroadcastToTenant(tenantID string, message Message) {
	h.mu.RLock()
	clients := make([]*Client, 0)
	for client := range h.clients {
		if client.TenantID == tenantID {
			clients = append(clients, client)
		}
	}
	h.mu.RUnlock()

	log.Printf("Broadcasting to tenant %s: %d clients connected, message type: %s", tenantID, len(clients), message.Type)

	// Send to clients outside of lock to avoid blocking
	for _, client := range clients {
		select {
		case client.Send <- message:
			log.Printf("Message sent to client %s", client.ID)
		default:
			// Channel full, try with timeout
			log.Printf("Channel full for client %s, using goroutine", client.ID)
			go func(c *Client, msg Message) {
				select {
				case c.Send <- msg:
					log.Printf("Message sent to client %s via goroutine", c.ID)
				case <-time.After(5 * time.Second):
					log.Printf("Timeout sending to client %s", c.ID)
				}
			}(client, message)
		}
	}
}

func (h *Hub) BroadcastToUser(userID string, message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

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
