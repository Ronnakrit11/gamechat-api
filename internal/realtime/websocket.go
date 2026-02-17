package realtime

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Connection struct {
	*websocket.Conn
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024
)

func HandleWebSocket(conn *websocket.Conn, hub *Hub, jwtSecret string) {
	// Get token from query
	token := conn.Query("token")
	if token == "" {
		log.Println("No token provided")
		conn.Close()
		return
	}

	// Verify token
	claims, err := verifyToken(token, jwtSecret)
	if err != nil {
		log.Printf("Invalid token: %v", err)
		conn.Close()
		return
	}

	userID, _ := claims["sub"].(string)
	tenantID, _ := claims["tenant_id"].(string)

	log.Printf("WebSocket client connecting - UserID: %s, TenantID: %s", userID, tenantID)

	client := &Client{
		ID:       uuid.New().String(),
		TenantID: tenantID,
		UserID:   userID,
		Conn:     &Connection{conn},
		Send:     make(chan Message, 256),
	}

	hub.Register(client)
	log.Printf("WebSocket client registered - ClientID: %s, TenantID: %s", client.ID, tenantID)

	go writePump(client, hub)
	readPump(client, hub)
}

func verifyToken(tokenString, jwtSecret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

func readPump(client *Client, hub *Hub) {
	defer func() {
		hub.Unregister(client)
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Failed to parse message: %v", err)
			continue
		}

		// Handle different message types
		switch msg.Type {
		case "ping":
			client.Send <- Message{Type: "pong", Payload: nil}
		case "typing":
			// Broadcast typing indicator to tenant
			hub.BroadcastToTenant(client.TenantID, Message{
				Type: "typing",
				Payload: map[string]interface{}{
					"userId":         client.UserID,
					"conversationId": msg.Payload,
				},
			})
		}
	}
}

func writePump(client *Client, hub *Hub) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("Failed to marshal message: %v", err)
				continue
			}

			if err := client.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
