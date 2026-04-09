package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type commentController struct {
	commentUC service_interface.CommentService
}

func NewCommentController(commentUC service_interface.CommentService) *commentController {
	return &commentController{commentUC: commentUC}
}

// CreateComment godoc
//
// @Summary     Create Comment
// @Description Create Comment
// @Tags        comment
// @Security    BearerAuth
// @Param       user body request.CreateComment true "Comment"
// @Success     200
// @Router      /api/v0/comments [post]
func (h *commentController) CreateComment(c *fiber.Ctx) error {
	fmt.Println("CREATE COMMENT HANDLER CALLED")
	var req request.CreateComment
	if err := httphelper.ReadRequestBody(c, &req); err != nil {
		fmt.Println("READ BODY ERROR:", err)
		return httphelper.WriteJSONError(c, err)
	}
	fmt.Println("REQ:", req)

	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	comment := req.ToDomain()
	comment.UserID = domain.UserID(userID)

	err = h.commentUC.Create(c.Context(), comment)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusCreated)
}

// ListComments godoc
//
// @Summary     List Comments
// @Description List Comments
// @Tags        comment
// @Param       video_id query string false "Video ID"
// @Param       photo_id query string false "Photo ID"
// @Success     200 {array} response.Comment "success"
// @Router      /api/v0/comments [get]
func (h *commentController) ListComments(c *fiber.Ctx) error {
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

	comments, err := h.commentUC.List(c.Context(), videoID, photoID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	result := make([]response.Comment, len(comments))
	for i, cm := range comments {
		result[i] = response.CommentFromDomain(cm)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
