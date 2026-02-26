package controllers

import (
	"log"
	"warehouse-app/config"
	"warehouse-app/lib"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

type WebSocketController struct {
	hub *lib.Hub
	cfg *config.Config
}

func NewWebSocketController(hub *lib.Hub, cfg *config.Config) *WebSocketController {
	return &WebSocketController{hub: hub, cfg: cfg}
}

// Upgrade checks if the request is a WebSocket upgrade
func (ctrl *WebSocketController) Upgrade(c *fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(c) {
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}

// Handle is the actual WebSocket handler
func (ctrl *WebSocketController) Handle(c *websocket.Conn) {
	// Get token from query param: ws://host/ws?token=xxx
	token := c.Query("token")
	if token == "" {
		log.Println("[WS] missing token, closing")
		c.Close()
		return
	}

	userID, err := utils.GetUserIDFromToken(ctrl.cfg, "Bearer "+token)
	if err != nil {
		log.Printf("[WS] invalid token: %v", err)
		c.Close()
		return
	}

	client := &lib.Client{
		UserID: userID,
		Conn:   c,
		Send:   make(chan []byte, 64),
	}

	ctrl.hub.Register(client)
	defer ctrl.hub.Unregister(client)

	// Goroutine: write messages from Send channel to WebSocket
	go func() {
		for msg := range client.Send {
			if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Printf("[WS] write error user %s: %v", userID, err)
				return
			}
		}
	}()

	// Read loop — keep connection alive, handle ping/client messages
	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err) {
				log.Printf("[WS] user %s unexpected close: %v", userID, err)
			}
			break
		}
		log.Printf("[WS] received from user %s: %s", userID, string(msg))
		// Bisa handle ping atau message dari client di sini jika perlu
	}
}
