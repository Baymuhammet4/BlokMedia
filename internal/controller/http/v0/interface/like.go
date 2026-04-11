package v0_interface

import "github.com/gofiber/fiber/v2"

type LikeController interface {
	CreateLike(c *fiber.Ctx) error
	DeleteLike(c *fiber.Ctx) error
	ListLikes(c *fiber.Ctx) error
}
