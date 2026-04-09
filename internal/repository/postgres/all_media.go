package postgres

import (
	"blok/internal/domain"
	"blok/internal/models"
	"blok/pkg/connection"
	"context"

	"github.com/google/uuid"
)

type allMediaRepository struct {
	psqlDB connection.DB
}

func NewAllMediaRepository(psqlDB connection.DB) *allMediaRepository {
	return &allMediaRepository{psqlDB: psqlDB}
}

func (a *allMediaRepository) List(ctx context.Context, userID domain.UserID, limit, offset int) ([]domain.Media, error) {
	var m []models.Media
	err := a.psqlDB.Select(ctx, &m,
		`SELECT * FROM all_media WHERE user_id != $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		uuid.UUID(userID), limit, offset)
	if err != nil {
		return nil, err
	}
	media := make([]domain.Media, len(m))
	for i, v := range m {
		media[i] = v.ToDomain()
	}
	return media, nil
}
