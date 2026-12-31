package category

import (
	"context"
	"errors"
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/service"
	"folderstructure/internal/storage"
	"strings"
	"unicode/utf8"
	apperrors "folderstructure/internal/constant/errors"

	"github.com/google/uuid"
)

// var _ service.Category = (*categoryService)(nil)

type categoryService struct {
	repository storage.CategoryInterface
}

func NewCategoryService(repository storage.CategoryInterface) service.Category {
	return &categoryService{
		repository: repository,
	}
}

func (s *categoryService) Create(ctx context.Context, userID uuid.UUID, name, description string) (*entity.Category, error) {
	if userID == uuid.Nil {
		return nil, apperrors.ErrInvalidCategory
	}

	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, apperrors.ErrInvalidCategory
	}

	created, err := s.repository.Create(ctx, &entity.Category{
		UserID:      userID,
		Name:        name,
		Description: description,
	})

	if errors.Is(err, apperrors.ErrCategoryAlreadyExists) {
		return nil, apperrors.ErrCategoryAlreadyExists
	}

	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *categoryService) GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Category, error) {
	if userID == uuid.Nil {
		return nil, apperrors.ErrInvalidCategory
	}

	categories, err := s.repository.GetAll(ctx, userID)
	if err != nil {
		return nil, err
	}

	return categories, nil
}

func (s *categoryService) GetByID(ctx context.Context, userID, categoryID uuid.UUID) (*entity.Category, error) {
	if userID == uuid.Nil {
		return nil, apperrors.ErrInvalidCategory
	}

	category, err := s.repository.GetByID(ctx, categoryID, userID)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) Update(ctx context.Context, userID, categoryID uuid.UUID, name, description string) (*entity.Category, error) {
	if userID == uuid.Nil || categoryID == uuid.Nil {
		return nil, apperrors.ErrInvalidCategory
	}

	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, apperrors.ErrInvalidCategory
	}

	updated, err := s.repository.Update(ctx, &entity.Category{
		ID:          categoryID,
		UserID:      userID,
		Name:        name,
		Description: description,
	})

	if errors.Is(err, apperrors.ErrCategoryExists) {
		return nil, apperrors.ErrCategoryAlreadyExists
	}

	if errors.Is(err, apperrors.ErrCategoryNotFound) {
		return nil, apperrors.ErrCategoryNotFound
	}

	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *categoryService) SoftDelete(ctx context.Context, userID, categoryID uuid.UUID) error {
	if userID == uuid.Nil || categoryID == uuid.Nil {
		return apperrors.ErrInvalidCategory
	}

	err := s.repository.SoftDelete(ctx, categoryID, userID)
	if errors.Is(err, apperrors.ErrCategoryNotFound) {
		return apperrors.ErrCategoryNotFound
	}

	if err != nil {
		return err
	}

	return nil
}
