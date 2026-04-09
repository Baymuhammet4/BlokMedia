package v0_interface

import "github.com/gofiber/fiber/v2"

type CommentController interface {
	CreateComment(c *fiber.Ctx) error
	ListComments(c *fiber.Ctx) error
}
