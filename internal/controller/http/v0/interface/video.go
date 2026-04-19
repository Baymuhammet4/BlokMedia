package v0_interface

import "github.com/gofiber/fiber/v2"

type VideoController interface {
	CreateVideo(c *fiber.Ctx) error
	GetVideo(c *fiber.Ctx) error
	ListMyVideos(c *fiber.Ctx) error
	ListAllVideos(c *fiber.Ctx) error
	DeleteVideo(c *fiber.Ctx) error
}
