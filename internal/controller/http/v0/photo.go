package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	likeservice "blok/internal/service/like"
	"blok/pkg/httphelper"
	"fmt"
	"os"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type photoController struct {
	photoUC          service_interface.PhotoUseCase
	likeCountService *likeservice.CountService
}

func NewPhotoController(photoUC service_interface.PhotoUseCase, likeCountService *likeservice.CountService) *photoController {
	return &photoController{
		photoUC:          photoUC,
		likeCountService: likeCountService,
	}
}

// CreatePhoto godoc
//
// @Summary     Create Photo
// @Description Create Photo
// @Tags        photo
// @Security    BearerAuth
// @Param       title formData string true "Title"
// @Param       description formData string true "Description"
// @Param       photo formData file false "Photo file"
// @Success     200 {object} map[string]string "success"
// @Router      /api/v0/photos [post]
func (h *photoController) CreatePhoto(c *fiber.Ctx) error {
	var req request.CreatePhoto

	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	req.UserID = domain.UserID(userID)

	req.Title = c.FormValue("title")
	req.Description = c.FormValue("description")

	file, err := c.FormFile("photo")
	if err != nil {
		// Surat iberilmese-de dowam et, ýöne islege görä ýalňyş berip bilersiňiz.
		// Häzirlikçe boş goýýas.
	} else {
		// Burawlaýyş (directory) döret
		if err := os.MkdirAll("./uploads/originals", os.ModePerm); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		if err := os.MkdirAll("./uploads/photos", os.ModePerm); err != nil {
			return httphelper.WriteJSONError(c, err)
		}

		// Asyl suraty diske sakla
		originalUnique := uuid.New().String() + "_" + file.Filename
		originalPath := "./uploads/originals/" + originalUnique
		if err := c.SaveFile(file, originalPath); err != nil {
			return httphelper.WriteJSONError(c, err)
		}

		// WebP öwrülişige başla, ýalňyşlyk ýüze çyksa asyl faýly poz
		var webpFilePath string
		img, err := imaging.Open(originalPath)
		if err != nil {
			os.Remove(originalPath) // asyl faýly arassala
			return httphelper.WriteJSONError(c, fmt.Errorf("surat acyp bolmady: %w", err))
		}

		// Ölçegini 1200px inlige görä kiçelt (ýa-da galdyr)
		resized := imaging.Resize(img, 1200, 0, imaging.Lanczos)

		webpUnique := uuid.New().String() + ".webp"
		webpFilePath = "./uploads/photos/" + webpUnique
		out, err := os.Create(webpFilePath)
		if err != nil {
			os.Remove(originalPath) // asyl faýly arassala
			return httphelper.WriteJSONError(c, fmt.Errorf("WebP faýly döredip bolmady: %w", err))
		}
		defer out.Close()

		if err := webp.Encode(out, resized, &webp.Options{Quality: 80}); err != nil {
			out.Close()
			os.Remove(originalPath) // asyl faýly arassala
			os.Remove(webpFilePath) // ýerleşip bilmedik WebP faýlyny poz
			return httphelper.WriteJSONError(c, fmt.Errorf("WebP-e öwürme şowsuz: %w", err))
		}
		out.Close()

		// Hemme zat üstünlikli - URL-i belle we asyl faýly poz
		req.PhotoURL = "/uploads/photos/" + webpUnique
		os.Remove(originalPath) // Diňe webp galdy, asyl faýl gerek däl
	}

	photoID, err := h.photoUC.Create(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"photo_id": photoID})
}

// GetPhoto godoc
//
// @Summary     Get Photo
// @Description Get Photo
// @Tags        photo
// @Param       id path string true "Photo ID"
// @Success     200 {object} response.Photo "success"
// @Router      /api/v0/photos/{id} [get]
func (h *photoController) GetPhoto(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	photo, err := h.photoUC.Get(c.Context(), domain.PhotoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Redis-den like count al
	likesCount, _ := h.likeCountService.GetPhotoLikes(c.Context(), domain.PhotoID(id))
	photo.LikesCount = likesCount

	return c.Status(fiber.StatusOK).JSON(response.PhotoFromDomain(photo))
}

// ListMyPhotos godoc
//
// @Summary     List My Photos
// @Description Get current user's own photos
// @Tags        photo
// @Security    BearerAuth
// @Success     200 {array} response.Photo "success"
// @Router      /api/v0/photos/me [get]
func (h *photoController) ListMyPhotos(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	photos, err := h.photoUC.ListByUserID(c.Context(), domain.UserID(userID))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Photo, len(photos))
	for i, p := range photos {
		result[i] = response.PhotoFromDomain(p)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// ListAllPhotos godoc
//
// @Summary     List All Photos
// @Description Get all photos from all users (public)
// @Tags        photo
// @Success     200 {array} response.Photo "success"
// @Router      /api/v0/photos/all [get]
func (h *photoController) ListAllPhotos(c *fiber.Ctx) error {
	photos, err := h.photoUC.List(c.Context())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Photo, len(photos))
	for i, p := range photos {
		result[i] = response.PhotoFromDomain(p)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// DeletePhoto godoc
//
// @Summary     Delete Photo
// @Description Delete Photo
// @Tags        photo
// @Security    BearerAuth
// @Param       id path string true "Photo ID"
// @Success     204
// @Router      /api/v0/photos/{id} [delete]
func (h *photoController) DeletePhoto(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Suraty al
	photo, err := h.photoUC.Get(c.Context(), domain.PhotoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Eýe barlagy
	if uuid.UUID(photo.UserID) != userID {
		return httphelper.WriteJSONError(c, fiber.NewError(fiber.StatusForbidden, "Bu surat siziňki däl"))
	}

	err = h.photoUC.Delete(c.Context(), domain.PhotoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
