package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type likeController struct {
	likeUC service_interface.LikeService
}

func NewLikeController(likeUC service_interface.LikeService) *likeController {
	return &likeController{likeUC: likeUC}
}

// CreateLike godoc
//
// @Summary     Create Like
// @Description Create Like
// @Tags        like
// @Security    BearerAuth
// @Param       user body request.CreateLike true "Like"
// @Success     201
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

	return c.SendStatus(fiber.StatusCreated)
}

// DeleteLike godoc
//
// @Summary     Delete Like
// @Description Delete Like
// @Tags        like
// @Security    BearerAuth
// @Param       id path int true "Like ID"
// @Success     204
// @Router      /api/v0/likes/{id} [delete]
func (h *likeController) DeleteLike(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	err = h.likeUC.Delete(c.Context(), id)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ListLikes godoc
//
// @Summary     List Likes
// @Description List Likes
// @Tags        like
// @Param       video_id query string false "Video ID"
// @Param       photo_id query string false "Photo ID"
// @Success     200 {array} response.Like "success"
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
