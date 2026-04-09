package v0_interface

import "github.com/gofiber/fiber/v2"

type AllMediaController interface {
	ListAllMedia(c *fiber.Ctx) error
}
