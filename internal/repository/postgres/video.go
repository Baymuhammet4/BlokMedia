package postgres

import (
	"blok/internal/domain"
	"blok/pkg/connection"
	"context"

	"github.com/google/uuid"
)

type videoRepository struct {
	psqlDb connection.DB
}

func NewVideoRepository(psqlDB connection.DB) *videoRepository {
	return &videoRepository{psqlDb: psqlDB}
}

func (v *videoRepository) Create(ctx context.Context, video domain.Video) (*uuid.UUID, error) {
	var id uuid.UUID
	query := `INSERT INTO videos (user_id, title, description, video_url, thumbnail_url) VALUES($1, $2, $3, $4, $5) RETURNING video_id`
	err := v.psqlDb.QueryRow(ctx, query, video.UserID, video.Title, video.Description, video.VideoURL, video.ThumbnailURL).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &id, nil
}
