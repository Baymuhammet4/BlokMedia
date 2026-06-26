package postgres

import (
	"blok/internal/domain"
	"blok/internal/models"
	"blok/pkg/connection"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type likeRepository struct {
	psqlDB connection.DB
}

func NewLikeRepository(psqlDB connection.DB) *likeRepository {
	return &likeRepository{psqlDB: psqlDB}
}

func (c likeRepository) Create(ctx context.Context, like domain.Like) error {
	var videoID, photoID interface{}

	if uuid.UUID(like.VideoID) != (uuid.UUID{}) {
		videoID = uuid.UUID(like.VideoID)
	}
	if uuid.UUID(like.PhotoID) != (uuid.UUID{}) {
		photoID = uuid.UUID(like.PhotoID)
	}

	query := `INSERT INTO likes (video_id, photo_id, user_id) VALUES($1, $2, $3)`
	_, err := c.psqlDB.Exec(ctx, query, videoID, photoID, uuid.UUID(like.UserID))
	if err != nil {
		return err
	}
	return nil
}
func (c *likeRepository) List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Like, error) {
	var m []models.Like
	var err error

	if videoID != nil {
		err = c.psqlDB.Select(ctx, &m, `SELECT like_id, photo_id, user_id, video_id, created_at FROM likes WHERE video_id=$1`, uuid.UUID(*videoID))
	} else if photoID != nil {
		err = c.psqlDB.Select(ctx, &m, `SELECT like_id, photo_id, user_id, video_id, created_at FROM likes WHERE photo_id=$1`, uuid.UUID(*photoID))
	} else {
		err = c.psqlDB.Select(ctx, &m, `SELECT like_id, photo_id, user_id, video_id, created_at FROM likes`)
	}

	if err != nil {
		return nil, err
	}

	likes := make([]domain.Like, len(m))
	for i, l := range m {
		likes[i] = l.ToDomain()
	}
	return likes, nil
}

func (c *likeRepository) Delete(ctx context.Context, likeID int) error {
	_, err := c.psqlDB.Exec(ctx, `DELETE FROM likes WHERE like_id=$1`, likeID)
	if err != nil {
		return err
	}
	return nil
}

// DeleteByUserID
func (c *likeRepository) DeleteByUserID(ctx context.Context, userID domain.UserID) error {
	_, err := c.psqlDB.Exec(ctx, `DELETE FROM likes WHERE user_id=$1`, uuid.UUID(userID))
	return err
}

func (c *likeRepository) GetByID(ctx context.Context, likeID int) (domain.Like, error) {
	var m models.Like
	err := c.psqlDB.Get(ctx, &m, `SELECT like_id, user_id, video_id, photo_id, created_at FROM likes WHERE like_id=$1`, likeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Like{}, err
		}
		return domain.Like{}, err
	}
	return m.ToDomain(), nil
}

// ExistsByUserAndMedia barlayar: ulanyjy şol media-ny eýýäm halapdymy?
func (c *likeRepository) ExistsByUserAndMedia(ctx context.Context, userID domain.UserID, videoID *domain.VideoID, photoID *domain.PhotoID) (bool, error) {
	var count int
	var err error
	if videoID != nil {
		err = c.psqlDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM likes WHERE user_id = $1 AND video_id = $2`,
			uuid.UUID(userID), uuid.UUID(*videoID)).Scan(&count)
	} else if photoID != nil {
		err = c.psqlDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM likes WHERE user_id = $1 AND photo_id = $2`,
			uuid.UUID(userID), uuid.UUID(*photoID)).Scan(&count)
	}
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
