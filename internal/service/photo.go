package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
	"fmt"
	"os"
	"strings"
)

type photoUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewPhotoUseCase(psqlStore database.PSQLDBStore) *photoUseCase {
	return &photoUseCase{psqlStore: psqlStore}
}

func (p *photoUseCase) Create(ctx context.Context, photo domain.Photo) (string, error) {
	fmt.Println("create photo err", photo)
	id, err := p.psqlStore.PhotoRepo().Create(ctx, photo)
	if err != nil {
		return "", err
	}

	return id.String(), nil
}

func (p *photoUseCase) Get(ctx context.Context, photoID domain.PhotoID) (domain.Photo, error) {
	return p.psqlStore.PhotoRepo().GetByID(ctx, photoID)
}

func (p *photoUseCase) List(ctx context.Context) ([]domain.Photo, error) {
	return p.psqlStore.PhotoRepo().List(ctx)
}

func (p *photoUseCase) ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Photo, error) {
	return p.psqlStore.PhotoRepo().ListByUserID(ctx, userID)
}

func (p *photoUseCase) Delete(ctx context.Context, photoID domain.PhotoID) error {
	photo, err := p.psqlStore.PhotoRepo().GetByID(ctx, photoID)
	if err != nil {
		return err
	}

	// Faýly pozmaga synanyş, ýöne error bolsa diňe log et
	if photo.PhotoURL != "" {
		// "uploads/photos/abc.jpg" ýa-da "/uploads/photos/abc.jpg"
		cleanPath := strings.TrimPrefix(photo.PhotoURL, "/")
		err := os.Remove(cleanPath)
		if err != nil && !os.IsNotExist(err) {
			// Faýl ýok bolsa goýber, ýöne başga error bolsa log et
			fmt.Printf("warning: could not delete photo file %s: %v\n", photo.PhotoURL, err)
		}
	}

	return p.psqlStore.PhotoRepo().Delete(ctx, photoID)
}
