package redis

import (
	"folderstructure/platform/logger"

	"github.com/go-redis/redis/v8"
)

type RedisStore struct {
	client *redis.Client
	logger logger.Logger
}

func NewRedisStore(client *redis.Client, logger logger.Logger) *RedisStore {
	return &RedisStore{
		client: client,
		logger: logger,
	}
}
