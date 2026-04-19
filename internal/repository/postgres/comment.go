package postgres

import (
	"blok/internal/domain"
	"blok/internal/models"
	"blok/pkg/connection"
	"context"

	"github.com/google/uuid"
)

type commentRepository struct {
	psqlDB connection.DB
}

func NewCommentRepository(psqlDB connection.DB) *commentRepository {
	return &commentRepository{psqlDB: psqlDB}
}

func (c commentRepository) Create(ctx context.Context, comment domain.Comment) error {
	var videoID, photoID interface{}

	if uuid.UUID(comment.VideoID) != (uuid.UUID{}) {
		videoID = uuid.UUID(comment.VideoID)
	}
	if uuid.UUID(comment.PhotoID) != (uuid.UUID{}) {
		photoID = uuid.UUID(comment.PhotoID)
	}

	query := `INSERT INTO comments (video_id, photo_id, user_id, content) VALUES($1, $2, $3, $4)`
	_, err := c.psqlDB.Exec(ctx, query, videoID, photoID, uuid.UUID(comment.UserID), comment.Content)
	if err != nil {
		return err
	}
	return nil
}
func (c *commentRepository) List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Comment, error) {
	var m []models.Comment
	var err error

	if videoID != nil {
		err = c.psqlDB.Select(ctx, &m, `SELECT comment_id, photo_id, user_id, video_id, content, created_at FROM comments WHERE video_id=$1`, uuid.UUID(*videoID))
	} else if photoID != nil {
		err = c.psqlDB.Select(ctx, &m, `SELECT comment_id, photo_id, user_id, video_id, content, created_at FROM comments WHERE photo_id=$1`, uuid.UUID(*photoID))
	} else {
		err = c.psqlDB.Select(ctx, &m, `SELECT comment_id, photo_id, user_id, video_id, content, created_at FROM comments`)
	}

	if err != nil {
		return nil, err
	}

	comments := make([]domain.Comment, len(m))
	for i, c := range m {
		comments[i] = c.ToDomain()
	}
	return comments, nil
}

// DeleteByUserID
func (c *commentRepository) DeleteByUserID(ctx context.Context, userID domain.UserID) error {
	_, err := c.psqlDB.Exec(ctx, `DELETE FROM comments WHERE user_id=$1`, uuid.UUID(userID))
	return err
}
