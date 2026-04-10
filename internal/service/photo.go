package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
	"fmt"
	"os"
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

func (p *photoUseCase) Delete(ctx context.Context, photoID domain.PhotoID) error {
	photo, err := p.psqlStore.PhotoRepo().GetByID(ctx, domain.PhotoID(photoID))
	if err != nil {
		return err
	}

	// faýly poz
	os.Remove(photo.PhotoURL)

	return p.psqlStore.PhotoRepo().Delete(ctx, photoID)
}
