package postgres

import (
	"blok/internal/database"
	"blok/internal/repository/postgres"
	postgres_interface "blok/internal/repository/postgres/interface"
	"blok/pkg/connection"
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

// Ensuring DataStore implements database.PSQLDBStore.
var _ database.PSQLDBStore = (*DataStore)(nil)

type DataStore struct {
	db          connection.DB
	user        postgres_interface.UserRepository
	userInit    sync.Once
	video       postgres_interface.VideoRepository
	videoInit   sync.Once
	photo       postgres_interface.PhotoRepository
	photoInit   sync.Once
	comment     postgres_interface.CommentRepository
	commentInit sync.Once
	media       postgres_interface.MediaRepository
	mediaInit   sync.Once
	like        postgres_interface.LikeRepository
	likeInit    sync.Once
	message     postgres_interface.MessageRepository
	messageInit sync.Once
}

// NewPSQLDBStore creates and returns a new instance of DataStore.
func NewPSQLDBStore(db connection.DBOps) database.PSQLDBStore {
	return &DataStore{
		db: db,
	}
}

// WithTransaction method is a transaction method for performing multitasks.
func (d *DataStore) WithTransaction(ctx context.Context, transactionFn database.Transaction) error {
	// Assert that the db implements DBOps for transaction capabilities.
	db, ok := d.db.(connection.DBOps)
	if !ok {
		return errors.New("[postgres.WithTransaction]: err in type assertion")
	}

	// begin transaction.
	tx, err := db.Begin(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("[postgres.WithTransaction]: err in db.Begin: %w", err)
	}

	// Ensure the transaction is rolled back if an error occurs.
	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				zap.Any("rbErr in tx.Rollback", rbErr)
			}
			zap.Any("transaction rolled back due to error", err)
		}
	}()

	// Wrap the database in the transactional context.
	transactionalDB := &DataStore{db: tx}

	// Run the transaction function.
	err = transactionFn(transactionalDB)
	if err != nil {
		return fmt.Errorf("error during transaction function execution: %w", err)
	}

	// Commit the transaction if no error occurred during execution.
	if cErr := tx.Commit(ctx); cErr != nil {
		return fmt.Errorf("error in committing transaction: %w", cErr)
	}

	return nil
}

func (d *DataStore) UserRepo() postgres_interface.UserRepository {
	d.userInit.Do(func() {
		d.user = postgres.NewUserRepository(d.db)
	})

	return d.user
}

func (d *DataStore) VideoRepo() postgres_interface.VideoRepository {
	d.videoInit.Do(func() {
		d.video = postgres.NewVideoRepository(d.db)
	})

	return d.video
}

func (d *DataStore) PhotoRepo() postgres_interface.PhotoRepository {
	d.photoInit.Do(func() {
		d.photo = postgres.NewPhotoRepository(d.db)
	})

	return d.photo
}

func (d *DataStore) CommentRepo() postgres_interface.CommentRepository {
	d.commentInit.Do(func() {
		d.comment = postgres.NewCommentRepository(d.db)
	})

	return d.comment
}

func (d *DataStore) MediaRepo() postgres_interface.MediaRepository {
	d.mediaInit.Do(func() {
		d.media = postgres.NewAllMediaRepository(d.db)
	})
	return d.media
}

func (d *DataStore) LikeRepo() postgres_interface.LikeRepository {
	d.likeInit.Do(func() {
		d.like = postgres.NewLikeRepository(d.db)
	})
	return d.like
}

func (d *DataStore) MessageRepo() postgres_interface.MessageRepository {
	d.messageInit.Do(func() {
		d.message = postgres.NewMessageRepository(d.db)
	})
	return d.message
}
