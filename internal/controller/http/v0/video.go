package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type videoController struct {
	videoUC service_interface.VideoUseCase
}

func NewVideoController(videoUC service_interface.VideoUseCase) *videoController {
	return &videoController{videoUC: videoUC}
}

// CreateVideo godoc
//
// @Summary 	Create Video
// @Description Create Video
// @Tags 		video
// @Security	BearerAuth
// @Param title formData string true "Title"
// @Param description formData string true "Description"
// @Param video formData file false "Video file"// @Success 	200 {object} response.TokenResponse "success"
// @Router 		/api/v0/videos [post]
func (h *videoController) CreateVideo(c *fiber.Ctx) error {
	var req request.CreateVideo

	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	req.UserID = domain.UserID(userID)

	req.Title = c.FormValue("title")
	req.Description = c.FormValue("description")

	file, err := c.FormFile("video")
	if err == nil {
		os.MkdirAll("./uploads/videos", os.ModePerm)
		if err = c.SaveFile(file, "./uploads/videos/"+file.Filename); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		req.VideoURL = "./uploads/videos/" + file.Filename
	}

	videoID, err := h.videoUC.Create(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"video_id": videoID})
}

// GetVideo godoc
//
// @Summary 	Get Video
// @Description Get Video
// @Tags 		video
// @Param 		id path string true "Video ID"
// @Success 	200 {object} response.Video "success"
// @Router 		/api/v0/videos/{id} [get]
func (h *videoController) GetVideo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	video, err := h.videoUC.Get(c.Context(), domain.VideoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(response.VideoFromDomain(video))
}

// ListVideo godoc
//
// @Summary 	List Video
// @Description Crealistte Video
// @Tags 		video
// @Success 	200 {array} response.Video "success"
// @Router 		/api/v0/videos [get]
func (h *videoController) ListVideo(c *fiber.Ctx) error {
	videos, err := h.videoUC.List(c.Context())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Video, len(videos))
	for i, v := range videos {
		result[i] = response.VideoFromDomain(v)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// DeleteVideo godoc
//
// @Summary 	Delete Video
// @Description Delete Video
// @Tags		video
// @Param id path string true "Video ID"
// @Security	BearerAuth
// @Success 	204
// @Router 		/api/v0/videos/{id} [delete]
func (h *videoController) DeleteVideo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	err = h.videoUC.Delete(c.Context(), domain.VideoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
