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
}
