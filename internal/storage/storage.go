package storage

import (
	"context"
	"errors"

	"folderstructure/internal/constant/entity"
	"time"
)

type UserInterface interface {
	Create(ctx context.Context, user *entity.User) (*entity.User, error)
	GetAll(ctx context.Context) ([]entity.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) (*entity.User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	EmailExists(ctx context.Context, email string) (bool, error)
}

type Redis interface {
	SaveSession(ctx context.Context, key string, session any, ttl time.Duration) error
	GetSession(ctx context.Context, key string) ([]byte, error)
	DeleteSession(ctx context.Context, key string) error
	ExpireSession(ctx context.Context, key string, ttl time.Duration) error
	GetTtl(ctx context.Context, key string) (time.Duration, error)
}
