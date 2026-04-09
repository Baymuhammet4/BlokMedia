package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
	"fmt"
)

type commentService struct {
	psqlStore database.PSQLDBStore
}

func NewCommentUseCase(psqlStore database.PSQLDBStore) *commentService {
	return &commentService{psqlStore: psqlStore}
}

func (c *commentService) Create(ctx context.Context, comment domain.Comment) error {
	fmt.Println("CREATE COMMENT:", comment)
	return c.psqlStore.CommentRepo().Create(ctx, comment)
}

func (c *commentService) List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Comment, error) {
	return c.psqlStore.CommentRepo().List(ctx, videoID, photoID)
}
