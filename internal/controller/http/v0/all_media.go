package v0

import (
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type allMediaController struct {
	allMediaUC service_interface.AllMediaService
}

func NewAllMediaController(allMediaUC service_interface.AllMediaService) *allMediaController {
	return &allMediaController{allMediaUC: allMediaUC}
}

// ListAllMedia godoc
//
// @Summary 	List All Media
// @Description List all media except current user
// @Tags 		media
// @Security	BearerAuth
// @Param 		limit query int false "Limit" default(10)
// @Param 		offset query int false "Offset" default(0)
// @Success 	200 {array} response.AllMedia "success"
// @Router 		/api/v0/media [get]
func (h *allMediaController) ListAllMedia(c *fiber.Ctx) error {
	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	media, err := h.allMediaUC.List(c.Context(), domain.UserID(userID), limit, offset)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.AllMedia, len(media))
	for i, v := range media {
		result[i] = response.AllMediaFromDomain(v)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
