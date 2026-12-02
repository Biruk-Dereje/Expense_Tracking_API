package product

import (
	"context"
	"errors"
	"strings"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/storage/products"

	"github.com/google/uuid"
)

type Service struct {
	storage products.Storage
}

func NewService(s products.Storage) *Service {
	return &Service{
		storage: s,
	}
}

func (s *Service) Create(
	ctx context.Context,
	p *entity.Product,
) error {

	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return errors.New("product name is required")
	}

	if p.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}

	// Validate price as a positive decimal here.
	if p.Price == "" || p.Price == "0" {
		return errors.New("price must be positive")
	}

	return s.storage.Create(ctx, p)
}

func (s *Service) GetAll(
	ctx context.Context,
) ([]entity.Product, error) {
	return s.storage.GetAll(ctx)
}

func (s *Service) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entity.Product, error) {
	return s.storage.GetByID(ctx, id)
}

func (s *Service) Update(
	ctx context.Context,
	p *entity.Product,
) error {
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

func (s *Service) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	return s.storage.Delete(ctx, id)
}
