package postgres

import (
	"blok/internal/domain"
	"blok/internal/models"
	"blok/pkg/connection"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type videoRepository struct {
	psqlDB connection.DB
}

func NewVideoRepository(psqlDB connection.DB) *videoRepository {
	return &videoRepository{psqlDB: psqlDB}
}

func (v *videoRepository) Create(ctx context.Context, video domain.Video) (*uuid.UUID, error) {
	var id uuid.UUID
	query := `INSERT INTO videos (user_id, title, description, video_url, thumbnail_url) VALUES($1, $2, $3, $4, $5) RETURNING video_id`
	err := v.psqlDB.QueryRow(ctx, query, uuid.UUID(video.UserID), video.Title, video.Description, video.VideoURL, video.ThumbnailURL).Scan(&id)
	fmt.Println("CREATE ERR:", err)
	fmt.Println("ID:", id)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func (v *videoRepository) GetByID(ctx context.Context, videoID domain.VideoID) (domain.Video, error) {
	var m models.Video
	err := v.psqlDB.Get(ctx, &m, `SELECT video_id, user_id, thumbnail_url, title, description, video_url, created_at, updated_at 
	FROM videos WHERE video_id=$1`, uuid.UUID(videoID))
	fmt.Println("GET VIDEO ERR:", err)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Video{}, domain.ErrVideoNotFound
		}

		return domain.Video{}, err
	}

	return m.ToDomain(), nil
}

func (v *videoRepository) ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Video, error) {
	var m []models.Video
	err := v.psqlDB.Select(ctx, &m,
		`SELECT video_id, user_id, thumbnail_url, title, description, video_url, created_at, updated_at 
		 FROM videos WHERE user_id=$1 ORDER BY created_at DESC`,
		uuid.UUID(userID))
	if err != nil {
		return nil, err
	}
	videos := make([]domain.Video, len(m))
	for i, v := range m {
		videos[i] = v.ToDomain()
	}
	return videos, nil
}

func (v *videoRepository) Delete(ctx context.Context, videoID domain.VideoID) error {
	_, err := v.psqlDB.Exec(ctx,
		`DELETE FROM videos WHERE video_id=$1`, uuid.UUID(videoID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrVideoNotFound
		}
		return err
	}
	return nil
}

func (v *videoRepository) ListAll(ctx context.Context) ([]domain.Video, error) {
	var m []models.Video
	err := v.psqlDB.Select(ctx, &m, `SELECT * FROM videos ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	videos := make([]domain.Video, len(m))
	for i, v := range m {
		videos[i] = v.ToDomain()
	}
	return videos, nil
}

// DeleteByUserID
func (v *videoRepository) DeleteByUserID(ctx context.Context, userID domain.UserID) error {
	_, err := v.psqlDB.Exec(ctx, `DELETE FROM videos WHERE user_id=$1`, uuid.UUID(userID))
	return err
}
