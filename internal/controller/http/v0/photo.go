package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"fmt"
	"os"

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
// @Summary 	Create Photo
// @Description Create Photo
// @Tags 		photo
// @Security	BearerAuth
// @Param title formData string true "Title"
// @Param description formData string true "Description"
// @Param photo formData file false "Photo file"// @Success 	200 {object} response.TokenResponse "success"
// @Router 		/api/v0/photos [post]
func (h *photoController) CreatePhoto(c *fiber.Ctx) error {
	var req request.CreatePhoto

	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	req.UserID = domain.UserID(userID)

	req.Title = c.FormValue("title")
	req.Description = c.FormValue("description")
	fmt.Println("userID:", userID)
	fmt.Println("req.UserID:", req.UserID)
	fmt.Println("req.Title:", req.Title)

	// Suraty al
	file, err := c.FormFile("photo")
	if err == nil {
		os.MkdirAll("./uploads/photos", os.ModePerm)
		if err = c.SaveFile(file, "./uploads/photos/"+file.Filename); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		req.PhotoURL = "./uploads/photos/" + file.Filename
	}

	photoID, err := h.photoUC.Create(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"photo_id": photoID})
}

// GetPhoto godoc
//
// @Summary 	Get Photo
// @Description Get Photo
// @Tags 		photo
// @Param 		id path string true "Photo ID"
// @Success 	200 {object} response.Photo "success"
// @Router 		/api/v0/photos/{id} [get]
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

// ListPhoto godoc
//
// @Summary 	List Photo
// @Description Crealistte Photo
// @Tags 		photo
// @Success 	200 {array} response.Photo "success"
// @Router 		/api/v0/photos [get]
func (h *photoController) ListPhoto(c *fiber.Ctx) error {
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
// @Summary 	Delete Photo
// @Description Delete Photo
// @Tags		photo
// @Param id path string true "Photo ID"
// @Security	BearerAuth
// @Success 	204
// @Router 		/api/v0/photos/{id} [delete]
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
