package lib

import (
	"log"
	"sync"

	"github.com/gofiber/websocket/v2"
)

// Client represents a connected WebSocket user
type Client struct {
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

// Hub manages all active WebSocket connections
type Hub struct {
	mu      sync.RWMutex
	clients map[string][]*Client // userID -> multiple connections (multi-tab)
}

var globalHub *Hub

func NewHub() *Hub {
	globalHub = &Hub{
		clients: make(map[string][]*Client),
	}
	return globalHub
}

func GetHub() *Hub {
	return globalHub
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client.UserID] = append(h.clients[client.UserID], client)
	log.Printf("[Hub] user %s connected | total connections: %d", client.UserID, len(h.clients[client.UserID]))
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients := h.clients[client.UserID]
	for i, c := range clients {
		if c == client {
			h.clients[client.UserID] = append(clients[:i], clients[i+1:]...)
			break
		}
	}

	if len(h.clients[client.UserID]) == 0 {
		delete(h.clients, client.UserID)
	}

	close(client.Send)
	log.Printf("[Hub] user %s disconnected", client.UserID)
}

// SendToUser sends message to all connections of a specific user
func (h *Hub) SendToUser(userID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.clients[userID]
	if !ok {
		log.Printf("[Hub] user %s not connected, skipping", userID)
		return
	}

	for _, c := range clients {
		select {
		case c.Send <- message:
		default:
			log.Printf("[Hub] user %s send buffer full, dropping message", userID)
		}
	}
}

// Broadcast sends message to all connected users
func (h *Hub) Broadcast(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for userID, clients := range h.clients {
		for _, c := range clients {
			select {
			case c.Send <- message:
			default:
				log.Printf("[Hub] broadcast: user %s buffer full", userID)
			}
		}
	}
}

// IsOnline checks if a user is currently connected
func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}
