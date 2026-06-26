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
	"os/exec"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type videoController struct {
	videoUC          service_interface.VideoUseCase
	likeCountService *likeservice.CountService
}

func NewVideoController(videoUC service_interface.VideoUseCase, likeCountService *likeservice.CountService) *videoController {
	return &videoController{
		videoUC:          videoUC,
		likeCountService: likeCountService,
	}
}

// CreateVideo godoc
//
// @Summary     Create Video
// @Description Upload new video with thumbnail generation
// @Tags        video
// @Security    BearerAuth
// @Param       title formData string true "Video title"
// @Param       description formData string true "Video description"
// @Param       video formData file true "Video file (MP4, MKV, etc)"
// @Success     200 {object} map[string]string "video_id"
// @Failure     400 {object} map[string]interface{} "Bad request"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Router      /api/v0/videos [post]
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
		os.MkdirAll("./uploads/thumbnails", os.ModePerm)

		// Video
		videoExt := filepath.Ext(file.Filename)
		videoUnique := uuid.New().String() + videoExt
		videoPath := "./uploads/videos/" + videoUnique
		c.SaveFile(file, videoPath)
		req.VideoURL = "/uploads/videos/" + videoUnique

		// Thumbnail (FFmpeg)
		thumbUnique := uuid.New().String() + ".jpg"
		thumbPath := "./uploads/thumbnails/" + thumbUnique
		cmd := exec.Command("ffmpeg",
			"-i", videoPath,
			"-ss", "00:00:01.000",
			"-vframes", "1",
			"-vf", "scale=320:-1",
			thumbPath,
		)
		cmd.Run()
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
// @Summary     Get Video by ID
// @Description Get single video with like count
// @Tags        video
// @Param       id path string true "Video ID (UUID)"
// @Success     200 {object} response.Video "Video details with likes count"
// @Failure     404 {object} map[string]interface{} "Video not found"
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

	// Redis-den like count al
	likesCount, _ := h.likeCountService.GetVideoLikes(c.Context(), domain.VideoID(id))
	video.LikesCount = likesCount

	return c.Status(fiber.StatusOK).JSON(response.VideoFromDomain(video))
}

// ListMyVideos godoc
//
// @Summary     List My Videos
// @Description Get current user's own videos with like counts
// @Tags        video
// @Security    BearerAuth
// @Success     200 {array} response.Video "List of user's videos"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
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

	videoIDs := make([]domain.VideoID, len(videos))
	for i, v := range videos {
		videoIDs[i] = v.VideoID
	}

	likesMap, _ := h.likeCountService.GetMultipleVideosLikes(c.Context(), videoIDs)

	result := make([]response.Video, len(videos))
	for i, v := range videos {
		if count, ok := likesMap[fmt.Sprint(v.VideoID)]; ok {
			v.LikesCount = count
		}
		result[i] = response.VideoFromDomain(v)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// ListAllVideos godoc
//
// @Summary     List All Videos
// @Description Get all videos from all users (public) with like counts
// @Tags        video
// @Success     200 {array} response.Video "All videos with likes count"
// @Router      /api/v0/videos/all [get]
func (h *videoController) ListAllVideos(c *fiber.Ctx) error {
	videos, err := h.videoUC.ListAll(c.Context())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	videoIDs := make([]domain.VideoID, len(videos))
	for i, v := range videos {
		videoIDs[i] = v.VideoID
	}

	likesMap, _ := h.likeCountService.GetMultipleVideosLikes(c.Context(), videoIDs)

	result := make([]response.Video, len(videos))
	for i, v := range videos {
		if count, ok := likesMap[fmt.Sprint(v.VideoID)]; ok {
			v.LikesCount = count
		}
		result[i] = response.VideoFromDomain(v)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// DeleteVideo godoc
//
// @Summary     Delete Video
// @Description Delete video by ID (owner only)
// @Tags        video
// @Security    BearerAuth
// @Param       id path string true "Video ID (UUID)"
// @Success     204 "No content"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Failure     403 {object} map[string]interface{} "Forbidden - not your video"
// @Failure     404 {object} map[string]interface{} "Video not found"
// @Router      /api/v0/videos/{id} [delete]
func (h *videoController) DeleteVideo(c *fiber.Ctx) error {
	// 1. Token-den ulanyjy ID-sini al
	userID, err := middleware.GetUserIDFromFiber(c)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// 2. Parametrdäki wideo ID-sini al
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// 3. Wideo maglumatyny al (eýesini bilmek üçin)
	video, err := h.videoUC.Get(c.Context(), domain.VideoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// 4. Eýe barlagy
	if uuid.UUID(video.UserID) != userID {
		return httphelper.WriteJSONError(c, fiber.NewError(fiber.StatusForbidden, "Bu wideo siziňki däl"))
	}

	// 5. Pozmak
	err = h.videoUC.Delete(c.Context(), domain.VideoID(id))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
