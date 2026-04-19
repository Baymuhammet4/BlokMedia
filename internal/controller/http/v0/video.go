package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"os"
	"os/exec"
	"path/filepath"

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
// @Summary     Create Video
// @Description Create Video
// @Tags        video
// @Security    BearerAuth
// @Param       title formData string true "Title"
// @Param       description formData string true "Description"
// @Param       video formData file false "Video file"
// @Success     200 {object} map[string]string "success"
// @Router      /api/v0/videos [post]
// CreateVideo - täze video goşmak
func (h *videoController) CreateVideo(c *fiber.Ctx) error {
	var req request.CreateVideo

	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	req.UserID = domain.UserID(userID)

	req.Title = c.FormValue("title")
	req.Description = c.FormValue("description")

	file, err := c.FormFile("video")
	if err == nil {
		os.MkdirAll("./uploads/videos", os.ModePerm)

		// Original video
		videoExt := filepath.Ext(file.Filename)
		videoUnique := uuid.New().String() + videoExt
		videoPath := "./uploads/videos/" + videoUnique

		if err = c.SaveFile(file, videoPath); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		req.VideoURL = "/uploads/videos/" + videoUnique

		// Thumbnail döret
		thumbUnique := uuid.New().String() + ".jpg"
		thumbPath := "./uploads/thumbnails/" + thumbUnique
		os.MkdirAll("./uploads/thumbnails", os.ModePerm)

		// FFmpeg bilen thumbnail döret
		cmd := exec.Command("ffmpeg",
			"-i", videoPath,
			"-ss", "00:00:01.000",
			"-vframes", "1",
			"-vf", "scale=320:-1",
			thumbPath,
		)
		cmd.Run() // error barlamaly

		req.ThumbnailURL = "/uploads/thumbnails/" + thumbUnique
	}

	videoID, err := h.videoUC.Create(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"video_id": videoID})
}

// GetVideo godoc
//
// @Summary     Get Video
// @Description Get Video by ID
// @Tags        video
// @Param       id path string true "Video ID"
// @Success     200 {object} response.Video "success"
// @Router      /api/v0/videos/{id} [get]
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

// ListMyVideos godoc
//
// @Summary     List My Videos
// @Description Get current user's own videos
// @Tags        video
// @Security    BearerAuth
// @Success     200 {array} response.Video "success"
// @Router      /api/v0/videos/me [get]
func (h *videoController) ListMyVideos(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	videos, err := h.videoUC.ListByUserID(c.Context(), domain.UserID(userID))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Video, len(videos))
	for i, v := range videos {
		result[i] = response.VideoFromDomain(v)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// ListAllVideos godoc
//
// @Summary     List All Videos
// @Description Get all videos from all users (public)
// @Tags        video
// @Success     200 {array} response.Video "success"
// @Router      /api/v0/videos/all [get]
func (h *videoController) ListAllVideos(c *fiber.Ctx) error {
	videos, err := h.videoUC.ListAll(c.Context())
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
// @Summary     Delete Video
// @Description Delete Video
// @Tags        video
// @Security    BearerAuth
// @Param       id path string true "Video ID"
// @Success     204
// @Router      /api/v0/videos/{id} [delete]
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
