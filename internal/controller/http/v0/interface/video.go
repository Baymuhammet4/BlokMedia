package v0_interface

import "github.com/gofiber/fiber/v2"

type VideoController interface {
	CreateVideo(c *fiber.Ctx) error
	GetVideo(c *fiber.Ctx) error
	ListVideo(c *fiber.Ctx) error
	DeleteVideo(c *fiber.Ctx) error
}
