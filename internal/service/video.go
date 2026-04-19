package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
	"fmt"
	"os"
	"strings"
)

type videoUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewVideoUseCase(psqlStore database.PSQLDBStore) *videoUseCase {
	return &videoUseCase{psqlStore: psqlStore}
}

func (v *videoUseCase) Create(ctx context.Context, video domain.Video) (string, error) {
	fmt.Println("create video err", video)
	id, err := v.psqlStore.VideoRepo().Create(ctx, video)
	if err != nil {
		return "", err
	}

	return id.String(), nil
}

func (v *videoUseCase) Get(ctx context.Context, videoID domain.VideoID) (domain.Video, error) {
	return v.psqlStore.VideoRepo().GetByID(ctx, videoID)
}

func (v *videoUseCase) ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Video, error) {
	return v.psqlStore.VideoRepo().ListByUserID(ctx, userID)
}

func (v *videoUseCase) Delete(ctx context.Context, videoID domain.VideoID) error {
	video, err := v.psqlStore.VideoRepo().GetByID(ctx, videoID)
	if err != nil {
		return err
	}

	// Video faýlyny poz
	if video.VideoURL != "" {
		cleanPath := strings.TrimPrefix(video.VideoURL, "/")
		if err := os.Remove(cleanPath); err != nil && !os.IsNotExist(err) {
			fmt.Printf("warning: could not delete video file %s: %v\n", video.VideoURL, err)
		}
	}

	// Thumbnail faýlyny poz
	if video.ThumbnailURL != "" {
		cleanPath := strings.TrimPrefix(video.ThumbnailURL, "/")
		if err := os.Remove(cleanPath); err != nil && !os.IsNotExist(err) {
			fmt.Printf("warning: could not delete thumbnail file %s: %v\n", video.ThumbnailURL, err)
		}
	}

	return v.psqlStore.VideoRepo().Delete(ctx, videoID)
}

// ListAll - ähli videolary getir (public)
func (v *videoUseCase) ListAll(ctx context.Context) ([]domain.Video, error) {
	return v.psqlStore.VideoRepo().ListAll(ctx)
}
