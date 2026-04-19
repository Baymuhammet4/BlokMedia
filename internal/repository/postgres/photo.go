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

type photoRepository struct {
	psqlDB connection.DB
}

func NewPhotoRepository(psqlDB connection.DB) *photoRepository {
	return &photoRepository{psqlDB: psqlDB}
}

func (p *photoRepository) Create(ctx context.Context, photo domain.Photo) (*uuid.UUID, error) {
	var id uuid.UUID
	query := `INSERT INTO photos (user_id, title, description, photo_url) VALUES($1, $2, $3, $4) RETURNING photo_id`
	err := p.psqlDB.QueryRow(ctx, query, uuid.UUID(photo.UserID), photo.Title, photo.Description, photo.PhotoURL).Scan(&id)
	fmt.Println("CREATE ERR:", err)
	fmt.Println("ID:", id)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func (p *photoRepository) GetByID(ctx context.Context, photoID domain.PhotoID) (domain.Photo, error) {
	var m models.Photo
	err := p.psqlDB.Get(ctx, &m, `SELECT photo_id, user_id, title, description, photo_url, created_at, updated_at 
	FROM photos WHERE photo_id=$1`, uuid.UUID(photoID))
	fmt.Println("GET photo ERR:", err)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Photo{}, domain.ErrPhotoNotFound
		}

		return domain.Photo{}, err
	}

	return m.ToDomain(), nil
}

func (p *photoRepository) List(ctx context.Context) ([]domain.Photo, error) {
	var m []models.Photo
	err := p.psqlDB.Select(ctx, &m, `SELECT photo_id, user_id, title, description, photo_url, created_at, updated_at 
	FROM photos`)
	if err != nil {
		return nil, err

	}
	photos := make([]domain.Photo, len(m))
	for i, p := range m {
		photos[i] = p.ToDomain()
	}
	return photos, nil
}

func (p *photoRepository) ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Photo, error) {
	var m []models.Photo
	err := p.psqlDB.Select(ctx, &m,
		`SELECT photo_id, user_id, title, description, photo_url, created_at, updated_at 
		 FROM photos WHERE user_id=$1 ORDER BY created_at DESC`,
		uuid.UUID(userID))
	if err != nil {
		return nil, err
	}
	photos := make([]domain.Photo, len(m))
	for i, p := range m {
		photos[i] = p.ToDomain()
	}
	return photos, nil
}

func (p *photoRepository) Delete(ctx context.Context, photoID domain.PhotoID) error {
	_, err := p.psqlDB.Exec(ctx,
		`DELETE FROM photos WHERE photo_id=$1`, uuid.UUID(photoID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPhotoNotFound
		}
		return err
	}
	return nil
}

// DeleteByUserID
func (p *photoRepository) DeleteByUserID(ctx context.Context, userID domain.UserID) error {
	_, err := p.psqlDB.Exec(ctx, `DELETE FROM photos WHERE user_id=$1`, uuid.UUID(userID))
	return err
}
