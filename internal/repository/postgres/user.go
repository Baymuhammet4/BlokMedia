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

type userRepository struct {
	psqlDB connection.DB
}

func NewUserRepository(psqlDB connection.DB) *userRepository {
	return &userRepository{psqlDB: psqlDB}
}

func (r *userRepository) Create(ctx context.Context, user domain.User) (*uuid.UUID, error) {
	var id uuid.UUID
	query := `INSERT INTO users (username, user_photo, password, email) VALUES ($1, $2, $3, $4) RETURNING user_id`
	err := r.psqlDB.QueryRow(ctx, query, user.Username, user.UserPhoto, user.Password, user.Email).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	var m models.User
	err := r.psqlDB.Get(ctx, &m,
		`SELECT user_id, username, email, password, created_at, updated_at
		 FROM users WHERE username = $1`, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}
	return m.ToDomain(), nil
}

func (r *userRepository) Update(ctx context.Context, userID domain.UserID, user domain.User) error {
	query := `
		UPDATE users SET 
			username = CASE WHEN $1 != '' THEN $1 ELSE username END,
			email = CASE WHEN $2 != '' THEN $2 ELSE email END,
			user_photo = CASE WHEN $3 != '' THEN $3 ELSE user_photo END,
			password = CASE WHEN $4 != '' THEN $4 ELSE password END,
			updated_at = now()
		WHERE user_id = $5
	`

	_, err := r.psqlDB.Exec(ctx, query,
		user.Username,
		user.Email,
		user.UserPhoto,
		user.Password,
		uuid.UUID(userID))

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		return err
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, userID domain.UserID) error {
	_, err := r.psqlDB.Exec(ctx,
		`DELETE FROM users WHERE user_id=$1`, uuid.UUID(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		return err
	}
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, ID domain.UserID) (domain.User, error) {
	fmt.Println("get by id", ID)
	var m models.User
	err := r.psqlDB.Get(ctx, &m,
		`SELECT user_id, user_photo, username, email, password, created_at, updated_at
		 FROM users WHERE user_id = $1`, uuid.UUID(ID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}
	return m.ToDomain(), nil
}
