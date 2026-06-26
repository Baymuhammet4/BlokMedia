package v0_interface

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

type MessageController interface {
	GetUsers(c *fiber.Ctx) error
	GetConversation(c *fiber.Ctx) error
	SendMessage(c *fiber.Ctx) error
	WebSocket(c *fiber.Ctx) error
	HandleWebSocket(c *websocket.Conn)
}
