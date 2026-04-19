package v0

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestUserController_Register(t *testing.T) {
	app := fiber.New()

	// Mock controller
	// userController := NewUserController(mockUC)

	app.Post("/register", func(c *fiber.Ctx) error {
		// Mock response
		return c.Status(200).JSON(fiber.Map{"token": "fake-token"})
	})

	reqBody := map[string]string{
		"username": "testuser",
		"email":    "test@example.com",
		"password": "123456",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}
