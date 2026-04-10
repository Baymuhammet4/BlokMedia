package v0_interface

import "github.com/gofiber/fiber/v2"

type PhotoController interface {
	CreatePhoto(c *fiber.Ctx) error
	GetPhoto(c *fiber.Ctx) error
	ListPhoto(c *fiber.Ctx) error
	DeletePhoto(c *fiber.Ctx) error
}
