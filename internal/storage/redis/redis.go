package redis

import (
	"context"
	"encoding/json"
	"errors"
	"folderstructure/internal/constant"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

func (r *RedisStore) SaveSession(ctx context.Context, key string, session any, ttl time.Duration) error {
	logCtx := constant.STORAGE_REDIS

	data, err := json.Marshal(session)
	if err != nil {
		r.logger.Named(logCtx).Error(ctx, "Failed to marshal", zap.Any("session", session))
		return err
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		r.logger.Named(logCtx).Error(ctx, "Failed to set session", zap.Any("session", data))

		return err
	}
	r.logger.Named(logCtx).Info(ctx, "session saved successfully", zap.Any("session", session))

	return nil
}

func (r *RedisStore) GetSession(ctx context.Context, key string) ([]byte, error) {
	logCtx := constant.STORAGE_REDIS

	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			r.logger.Named(logCtx).Error(ctx, "Failed to get session", zap.Any("session", data))

			return nil, redis.Nil
		}
		r.logger.Named(logCtx).Error(ctx, "Failed to marshal", zap.Any("session", data))

		return nil, err
	}
	r.logger.Named(logCtx).Info(ctx, "Session Retrieved successfully", zap.Any("session", data))

	return data, nil
}

func (r *RedisStore) DeleteSession(ctx context.Context, key string) error {
	logCtx := constant.STORAGE_REDIS

	if err := r.client.Del(ctx, key).Err(); err != nil {
		r.logger.Named(logCtx).Error(ctx, "Failed to delete session")

		return err
	}
	r.logger.Named(logCtx).Info(ctx, "session deleted successfully")

	return nil
}

func (r *RedisStore) ExpireSession(ctx context.Context, key string, ttl time.Duration) error {
	logCtx := constant.STORAGE_REDIS
	if err := r.client.Expire(ctx, key, ttl).Err(); err != nil {
		r.logger.Named(logCtx).Error(ctx, "Failed to expire session", zap.Any("ttl", ttl))

		return err
	}
	r.logger.Named(logCtx).Info(ctx, "Expiring session", zap.Any("ttl", ttl))

	return nil
}
func (r *RedisStore) GetTtl(ctx context.Context, key string) (time.Duration, error) {
	logCtx := constant.STORAGE_REDIS

	res, err := r.client.TTL(ctx, key).Result()
	if err != nil {
		r.logger.Named(logCtx).Error(ctx, "Failed to get ttl", zap.Any("ttl", res))

		return 0, err
	}
	r.logger.Named(logCtx).Info(ctx, "TTl retrieved successfully", zap.Any("ttl", res))

	return res, nil
}
