
package products

import (
	"context"
	"errors"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/constant/model/persistencedb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/shopspring/decimal"
)

// Storage defines the operations that Product storage must support.
type Storage interface {
	Create(ctx context.Context, p *entity.Product) error
	GetAll(ctx context.Context) ([]entity.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	Update(ctx context.Context, p *entity.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// Repository communicates with the PostgreSQL database.
type Repository struct {
	persistence persistencedb.PersistenceDB
}

// NewProducts creates a new Product repository.
func NewProducts(persistence persistencedb.PersistenceDB) *Repository {
	return &Repository{
		persistence: persistence,
	}
}

// toEntity converts a SQLC database Product into our application Product.
func toEntity(p db.Product) entity.Product {
	return entity.Product{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price.String(),
		Quantity:    p.Quantity,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// parsePrice converts the string price into decimal.Decimal.
func parsePrice(price string) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(price)
	if err != nil {
		return decimal.Zero, errors.New("invalid product price")
	}

	if !amount.IsPositive() {
		return decimal.Zero, errors.New("price must be greater than zero")
	}

	return amount, nil
}

// Create inserts a new Product into PostgreSQL.
func (r *Repository) Create(ctx context.Context, p *entity.Product) error {
	price, err := parsePrice(p.Price)
	if err != nil {
		return err
	}

	result, err := r.persistence.CreateProduct(ctx, db.CreateProductParams{
		Name:        p.Name,
		Description: p.Description,
		Price:       price,
		Quantity:    p.Quantity,
	})
	if err != nil {
		return err
	}

	created := toEntity(result)
	*p = created

	return nil
}

// GetAll retrieves all Products from PostgreSQL.
func (r *Repository) GetAll(ctx context.Context) ([]entity.Product, error) {
	rows, err := r.persistence.GetAllProducts(ctx)
	if err != nil {
		return nil, err
	}

	products := make([]entity.Product, 0, len(rows))

	for _, row := range rows {
		products = append(products, toEntity(row))
	}

	return products, nil
}

// GetByID retrieves one Product using its UUID.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Product, error) {
	result, err := r.persistence.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	product := toEntity(result)

	return &product, nil
}

// Update modifies an existing Product.
func (r *Repository) Update(ctx context.Context, p *entity.Product) error {
	price, err := parsePrice(p.Price)
	if err != nil {
		return err
	}

	result, err := r.persistence.UpdateProduct(ctx, db.UpdateProductParams{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       price,
		Quantity:    p.Quantity,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("product not found")
		}
		return err
	}

	updated := toEntity(result)
	*p = updated

	return nil
}

// Delete removes a Product using its UUID.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	rowsAffected, err := r.persistence.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("product not found")
	}

	return nil
}
