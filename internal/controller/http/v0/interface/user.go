package v0_interface

import "github.com/gofiber/fiber/v2"

type UserController interface {
	Register(c *fiber.Ctx) error
	Login(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Get(c *fiber.Ctx) error
}
