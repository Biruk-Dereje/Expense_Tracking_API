package service

import (
	"context"
	"errors"

	"folderstructure/internal/constant/entity"
)

var (
	ErrInvalidLibrary  = errors.New("invalid library")
	ErrLibraryNotFound = errors.New("library not found")
)

type Library interface {
	Create(ctx context.Context, library *entity.Library) error
	GetAll(ctx context.Context) ([]entity.Library, error)
	GetByID(ctx context.Context, id string) (*entity.Library, error)
	Update(ctx context.Context, library *entity.Library) (*entity.Library, error)
	SoftDelete(ctx context.Context, id string) error
}
