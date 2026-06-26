package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	likeservice "blok/internal/service/like"
	"blok/pkg/httphelper"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type likeController struct {
	likeUC           service_interface.LikeService
	likeCountService *likeservice.CountService
}

func NewLikeController(likeUC service_interface.LikeService, likeCountService *likeservice.CountService) *likeController {
	return &likeController{
		likeUC:           likeUC,
		likeCountService: likeCountService,
	}
}

// CreateLike godoc
//
// @Summary     Create Like
// @Description Add like to video or photo. You cannot like the same media twice.
// @Tags        like
// @Security    BearerAuth
// @Param       like body request.CreateLike true "Like object (video_id or photo_id)"
// @Success     201 "Created"
// @Failure     400 {object} map[string]interface{} "Bad request - invalid input"
// @Failure     401 {object} map[string]interface{} "Unauthorized - invalid or missing token"
// @Failure     409 {object} map[string]interface{} "Conflict - already liked this media"
// @Router      /api/v0/likes [post]
func (h *likeController) CreateLike(c *fiber.Ctx) error {
	var req request.CreateLike
	if err := httphelper.ReadRequestBody(c, &req); err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	like := req.ToDomain()
	like.UserID = domain.UserID(userID)

	err = h.likeUC.Create(c.Context(), like)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Redis like count +1
	if req.VideoID != nil {
		h.likeCountService.IncrementVideoLike(c.Context(), domain.VideoID(*req.VideoID))
	}
	if req.PhotoID != nil {
		h.likeCountService.IncrementPhotoLike(c.Context(), domain.PhotoID(*req.PhotoID))
	}

	return c.SendStatus(fiber.StatusCreated)
}

// DeleteLike godoc
//
// @Summary     Delete Like
// @Description Remove like from video or photo
// @Tags        like
// @Security    BearerAuth
// @Param       id path int true "Like ID"
// @Success     204 "No content"
// @Failure     400 {object} map[string]interface{} "Bad request - invalid like ID"
// @Failure     401 {object} map[string]interface{} "Unauthorized - invalid or missing token"
// @Failure     404 {object} map[string]interface{} "Not found - like does not exist"
// @Router      /api/v0/likes/{id} [delete]
func (h *likeController) DeleteLike(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Like-i al (haýsy video/photo-a degişli)
	like, err := h.likeUC.GetByID(c.Context(), id)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	err = h.likeUC.Delete(c.Context(), id)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	// Redis like count -1
	if like.VideoID != (domain.VideoID{}) {
		h.likeCountService.DecrementVideoLike(c.Context(), like.VideoID)
	}
	if like.PhotoID != (domain.PhotoID{}) {
		h.likeCountService.DecrementPhotoLike(c.Context(), like.PhotoID)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ListLikes godoc
//
// @Summary     List Likes
// @Description Get all likes for a specific video or photo
// @Tags        like
// @Param       video_id query string false "Video ID (UUID) - filter likes by video"
// @Param       photo_id query string false "Photo ID (UUID) - filter likes by photo"
// @Success     200 {array} response.Like "List of likes"
// @Failure     400 {object} map[string]interface{} "Bad request - invalid UUID format"
// @Router      /api/v0/likes [get]
func (h *likeController) ListLikes(c *fiber.Ctx) error {
	var videoID *domain.VideoID
	var photoID *domain.PhotoID

	if v := c.Query("video_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		vid := domain.VideoID(id)
		videoID = &vid
	}

	if p := c.Query("photo_id"); p != "" {
		id, err := uuid.Parse(p)
		if err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		pid := domain.PhotoID(id)
		photoID = &pid
	}

	likes, err := h.likeUC.List(c.Context(), videoID, photoID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Like, len(likes))
	for i, l := range likes {
		result[i] = response.LikeFromDomain(l)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
