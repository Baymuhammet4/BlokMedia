package database

import (
	postgres_interface "blok/internal/repository/postgres/interface"
	"context"
)

type Transaction func(dataStore PSQLDBStore) error

type PSQLDBStore interface {
	WithTransaction(ctx context.Context, txFn Transaction) error
	UserRepo() postgres_interface.UserRepository
	VideoRepo() postgres_interface.VideoRepository
	PhotoRepo() postgres_interface.PhotoRepository
	CommentRepo() postgres_interface.CommentRepository
	MediaRepo() postgres_interface.MediaRepository
	LikeRepo() postgres_interface.LikeRepository
	MessageRepo() postgres_interface.MessageRepository
}
