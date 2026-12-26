package storage

import (
	"context"
	"errors"
	"time"

	"folderstructure/internal/constant/entity"

	"github.com/google/uuid"
)

// Product represents the storage operations required by the Product module.

type Product interface {
	Create(ctx context.Context, p *entity.Product) error
	GetAll(ctx context.Context) ([]entity.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	Update(ctx context.Context, p *entity.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}

var (
	ErrUserNotFound             = errors.New("user not found")
	ErrUserExists               = errors.New("user already exists")
	ErrRefreshSessionNotFound   = errors.New("refresh session invalid")
	ErrCategoryNotFound         = errors.New("category not found")
	ErrCategoryExists           = errors.New("category already exists")
	ErrTransactionNotFound      = errors.New("transaction not found")
	ErrInvalidTransaction       = errors.New("invalid transaction")
	ErrInvalidTransactionFilter = errors.New("invalid transaction filter")
)

type UserInterface interface {
	Create(ctx context.Context, user *entity.User) (*entity.User, error)
	GetAll(
		ctx context.Context,
		role, search, sort, order string,
		limit, offset int32,
	) ([]entity.User, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) (*entity.User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	EmailExists(ctx context.Context, email string) (bool, error)
}

type RefreshSessionInterface interface {
	Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	Get(ctx context.Context, tokenHash string) (*entity.RefreshSession, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAll(ctx context.Context, userID uuid.UUID) error
	Rotate(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, expiresAt time.Time) error
}

type CategoryInterface interface {
	Create(ctx context.Context, category *entity.Category) (*entity.Category, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Category, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*entity.Category, error)
	Update(ctx context.Context, category *entity.Category) (*entity.Category, error)
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

// type TransactionFilter struct {
// 	StartDate  *time.Time
// 	EndDate    *time.Time
// 	CategoryID *uuid.UUID
// 	Type       string
// 	SortBy     string
// 	SortOrder  string
// 	PageSize   int32
// 	PageOffset int32
// }

type TransactionInterface interface {
	Create(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Transaction, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*entity.Transaction, error)
	Update(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
	Filter(ctx context.Context, userID uuid.UUID, filter entity.TransactionFilter) ([]entity.Transaction, int64, error)
	GetSummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) (*entity.TransactionSummary, error)
	GetDailySummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyTransactionSummary, error)
}
