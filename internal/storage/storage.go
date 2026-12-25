package storage

import (
	"context"
	"errors"
	"time"

	"folderstructure/internal/constant/entity"
<<<<<<< HEAD
	"time"
=======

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
	ErrUserNotFound           = errors.New("user not found")
	ErrUserExists             = errors.New("user already exists")
	ErrRefreshSessionNotFound = errors.New("refresh session invalid")
>>>>>>> 3a2f46b (feat: Implement refresh token functionality and user listing with pagination)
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

<<<<<<< HEAD
type Redis interface {
	SaveSession(ctx context.Context, key string, session any, ttl time.Duration) error
	GetSession(ctx context.Context, key string) ([]byte, error)
	DeleteSession(ctx context.Context, key string) error
	ExpireSession(ctx context.Context, key string, ttl time.Duration) error
	GetTtl(ctx context.Context, key string) (time.Duration, error)
=======
type RefreshSessionInterface interface {
	Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	Get(ctx context.Context, tokenHash string) (*entity.RefreshSession, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAll(ctx context.Context, userID uuid.UUID) error
	Rotate(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, expiresAt time.Time) error
>>>>>>> 3a2f46b (feat: Implement refresh token functionality and user listing with pagination)
}
