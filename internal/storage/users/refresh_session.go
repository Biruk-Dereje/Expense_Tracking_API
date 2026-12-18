package users

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/storage"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type refreshSessionRepository struct {
	client *redis.Client
}

func NewRefreshSessionStorageImplement(client *redis.Client) storage.RefreshSessionInterface {
	return &refreshSessionRepository{client: client}
}

func sessionKey(tokenHash string) string {
	return "refresh_session:" + tokenHash
}

func userSessionsKey(userID uuid.UUID) string {
	return "user_sessions:" + userID.String()
}

func (r *refreshSessionRepository) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return errors.New("expiration must be in the future")
	}

	payload, err := json.Marshal(entity.RefreshSession{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return err
	}

	pipe := r.client.TxPipeline()
	pipe.Set(ctx, sessionKey(tokenHash), payload, ttl)
	pipe.SAdd(ctx, userSessionsKey(userID), tokenHash)
	pipe.Expire(ctx, userSessionsKey(userID), ttl)
	_, err = pipe.Exec(ctx)
	return err
}

func (r *refreshSessionRepository) Get(ctx context.Context, tokenHash string) (*entity.RefreshSession, error) {
	val, err := r.client.Get(ctx, sessionKey(tokenHash)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, storage.ErrRefreshSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	var session entity.RefreshSession
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *refreshSessionRepository) Revoke(ctx context.Context, tokenHash string) error {
	session, err := r.Get(ctx, tokenHash)
	if err != nil {
		return err
	}

	pipe := r.client.TxPipeline()
	pipe.Del(ctx, sessionKey(tokenHash))
	pipe.SRem(ctx, userSessionsKey(session.UserID), tokenHash)
	_, err = pipe.Exec(ctx)
	return err
}

func (r *refreshSessionRepository) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	hashes, err := r.client.SMembers(ctx, userSessionsKey(userID)).Result()
	if err != nil {
		return err
	}

	pipe := r.client.TxPipeline()
	for _, h := range hashes {
		pipe.Del(ctx, sessionKey(h))
	}
	pipe.Del(ctx, userSessionsKey(userID))
	_, err = pipe.Exec(ctx)
	return err
}

func (r *refreshSessionRepository) Rotate(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, expiresAt time.Time) error {
	// Atomic check-and-rotate via Lua script prevents concurrent refresh race conditions
	script := redis.NewScript(`
		if redis.call("DEL", KEYS[1]) == 0 then
			return 0
		end
		redis.call("SREM", KEYS[3], ARGV[1])
		redis.call("SET", KEYS[2], ARGV[3], "PX", ARGV[4])
		redis.call("SADD", KEYS[3], ARGV[2])
		return 1
	`)

	ttlMs := time.Until(expiresAt).Milliseconds()
	if ttlMs <= 0 {
		return errors.New("expiration must be in the future")
	}

	payload, err := json.Marshal(entity.RefreshSession{
		UserID:    userID,
		TokenHash: newTokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return err
	}

	res, err := script.Run(ctx, r.client,
		[]string{sessionKey(oldTokenHash), sessionKey(newTokenHash), userSessionsKey(userID)},
		oldTokenHash, newTokenHash, string(payload), fmt.Sprintf("%d", ttlMs),
	).Int()
	if err != nil {
		return err
	}
	if res == 0 {
		return storage.ErrRefreshSessionNotFound
	}
	return nil
}
