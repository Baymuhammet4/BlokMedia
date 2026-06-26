package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"blok/pkg/ws"
	"encoding/json"
	"fmt"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type messageController struct {
	messageUC service_interface.MessageService
	wsManager *ws.Manager
}

func NewMessageController(messageUC service_interface.MessageService, wsManager *ws.Manager) *messageController {
	return &messageController{messageUC: messageUC, wsManager: wsManager}
}

// GetUsers godoc
//
// @Summary     Get Users
// @Description Get all users for chat
// @Tags        chat
// @Security    BearerAuth
// @Success     200 {array} response.UserList "success"
// @Router      /api/v0/chat/users [get]
func (h *messageController) GetUsers(c *fiber.Ctx) error {
	users, err := h.messageUC.GetUsers(c.Context())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	result := make([]response.UserList, len(users))
	for i, u := range users {
		result[i] = response.UserListFromDomain(u)
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

// GetConversation godoc
//
// @Summary     Get Conversation
// @Description Get conversation between two users
// @Tags        chat
// @Security    BearerAuth
// @Param       receiver_id path string true "Receiver ID"
// @Success     200 {array} response.Message "success"
// @Router      /api/v0/chat/{receiver_id} [get]
func (h *messageController) GetConversation(c *fiber.Ctx) error {
	claims := middleware.GetFiberJwtClaims(c)
	senderID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	receiverID, err := uuid.Parse(c.Params("receiver_id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	messages, err := h.messageUC.GetConversation(c.Context(), senderID, receiverID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	result := make([]response.Message, len(messages))
	for i, m := range messages {
		result[i] = response.MessageFromDomain(m)
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

// SendMessage godoc
//
// @Summary     Send Message
// @Description Send message to user
// @Tags        chat
// @Security    BearerAuth
// @Param       user body request.SendMessage true "Message"
// @Success     201
// @Router      /api/v0/chat [post]
func (h *messageController) SendMessage(c *fiber.Ctx) error {
	var req request.SendMessage
	if err := httphelper.ReadRequestBody(c, &req); err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	claims := middleware.GetFiberJwtClaims(c)
	senderID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	msg := req.ToDomain()
	msg.SenderID = domain.UserID(senderID)
	if err := h.messageUC.SendMessage(c.Context(), msg); err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	return c.SendStatus(fiber.StatusCreated)
}

// WebSocket godoc
//
// @Summary     WebSocket
// @Description WebSocket connection for chat
// @Tags        chat
// @Router      /api/v0/chat/ws [get]
func (h *messageController) WebSocket(c *fiber.Ctx) error {
	claims := middleware.GetFiberJwtClaims(c)
	if claims == nil {
		return fiber.ErrUnauthorized
	}
	c.Locals("userID", claims.UserID)
	return c.Next()
}

func (h *messageController) HandleWebSocket(c *websocket.Conn) {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		c.Close()
		return
	}

	h.wsManager.Add(userID, c)
	defer h.wsManager.Remove(userID)

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}

		var data map[string]string
		if err := json.Unmarshal(msg, &data); err != nil {
			continue
		}

		receiverID, ok := data["receiver_id"]
		if !ok {
			continue
		}
		content, ok := data["content"]
		if !ok {
			continue
		}

		// Diňe öz sender_id bilen iber
		msgToSend := fmt.Sprintf(`{"sender_id":"%s","content":"%s"}`, userID, content)
		h.wsManager.Send(receiverID, []byte(msgToSend))
	}
}
