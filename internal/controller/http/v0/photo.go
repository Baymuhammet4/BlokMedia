package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"os"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type photoController struct {
	photoUC service_interface.PhotoUseCase
}

func NewPhotoController(photoUC service_interface.PhotoUseCase) *photoController {
	return &photoController{photoUC: photoUC}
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
// CreatePhoto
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
	if err == nil {
		os.MkdirAll("./uploads/originals", os.ModePerm)
		os.MkdirAll("./uploads/photos", os.ModePerm)

		// Original surat
		originalUnique := uuid.New().String() + "_" + file.Filename
		originalPath := "./uploads/originals/" + originalUnique
		c.SaveFile(file, originalPath)

		// Webp öwrüp, ölçegle (max width: 1200px)
		webpUnique := uuid.New().String() + ".webp"
		webpPath := "./uploads/photos/" + webpUnique

		// Image aç we resize
		img, err := imaging.Open(originalPath)
		if err == nil {
			resized := imaging.Resize(img, 1200, 0, imaging.Lanczos)
			out, _ := os.Create(webpPath)
			webp.Encode(out, resized, &webp.Options{Quality: 80})
			out.Close()
		}

		req.PhotoURL = "/uploads/photos/" + webpUnique

		// Original faýly poz (indi gerek däl)
		os.Remove(originalPath)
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
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	err = h.photoUC.Delete(c.Context(), domain.PhotoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
