package storage

import (
	"context"
	"folderstructure/internal/constant/entity"
	"time"
)

type User interface {
	CreateUser(ctx context.Context, data entity.User) error
}

type Redis interface {
	SaveSession(ctx context.Context, key string, session any, ttl time.Duration) error
	GetSession(ctx context.Context, key string) ([]byte, error)
	DeleteSession(ctx context.Context, key string) error
	ExpireSession(ctx context.Context, key string, ttl time.Duration) error
	GetTtl(ctx context.Context, key string) (time.Duration, error)
}
