package library

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/service"
	"folderstructure/internal/storage"
)

type libraryService struct {
	storage storage.Library
}

func NewLibrary(libraryStorage storage.Library) service.Library {
	return &libraryService{storage: libraryStorage}
}

func validateLibrary(library *entity.Library) error {
	if library == nil {
		return fmt.Errorf("%w: library is required", service.ErrInvalidLibrary)
	}
	if strings.TrimSpace(library.Name) == "" {
		return fmt.Errorf("%w: name is required", service.ErrInvalidLibrary)
	}
	if strings.TrimSpace(library.Category) == "" {
		return fmt.Errorf("%w: category is required", service.ErrInvalidLibrary)
	}

	return nil
}

func (s *libraryService) Create(ctx context.Context, library *entity.Library) error {
	if err := validateLibrary(library); err != nil {
		return err
	}

	return s.storage.Create(ctx, library)
}

func (s *libraryService) GetAll(ctx context.Context) ([]entity.Library, error) {
	return s.storage.GetAll(ctx)
}

func (s *libraryService) GetByID(ctx context.Context, id string) (*entity.Library, error) {
	library, err := s.storage.GetByID(ctx, id)
	if errors.Is(err, storage.ErrLibraryNotFound) {
		return nil, service.ErrLibraryNotFound
	}
	return library, err
}

func (s *libraryService) Update(ctx context.Context, library *entity.Library) (*entity.Library, error) {
	if err := validateLibrary(library); err != nil {
		return nil, err
	}

	updated, err := s.storage.Update(ctx, library)
	if errors.Is(err, storage.ErrLibraryNotFound) {
		return nil, service.ErrLibraryNotFound
	}
	return updated, err
}

func (s *libraryService) SoftDelete(ctx context.Context, id string) error {
	err := s.storage.SoftDelete(ctx, id)
	if errors.Is(err, storage.ErrLibraryNotFound) {
		return service.ErrLibraryNotFound
	}
	return err
}
