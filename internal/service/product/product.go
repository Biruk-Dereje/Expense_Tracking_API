package product

import (
	"context"
	"errors"

	"folderstructure/internal/constant/entity"

	"github.com/google/uuid"
)

func (s *Product) Create(ctx context.Context, p *entity.Product) error {
	if p.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}

	// Validate price as a positive decimal here.
	if p.Price == "" || p.Price == "0" {
		return errors.New("price must be positive")
	}

	return s.storage.Create(ctx, p)
}

func (s *Product) GetAll(ctx context.Context) ([]entity.Product, error) {
	return s.storage.GetAll(ctx)
}

func (s *Product) GetByID(ctx context.Context, id uuid.UUID) (*entity.Product, error) {
	return s.storage.GetByID(ctx, id)
}

func (s *Product) Update(ctx context.Context, p *entity.Product) error {
	if p.Name == "" {
		return errors.New("product name is required")
	}

	if p.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}

	if p.Price == "" || p.Price == "0" {
		return errors.New("price must be positive")
	}

	return s.storage.Update(ctx, p)
}

func (s *Product) Delete(ctx context.Context, id uuid.UUID) error {
	return s.storage.Delete(ctx, id)
}
