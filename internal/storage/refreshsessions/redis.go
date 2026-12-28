package refreshsessions

import (
	"context"
	"errors"
	"time"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/storage"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	apperrors "folderstructure/internal/constant/errors"
)

const (
	tokenKeyPrefix = "auth:refresh:token:"
	userKeyPrefix  = "auth:refresh:user:"
)

type redisRefreshSessions struct {
	client *redis.Client
}

func NewRedisRefreshSessionStorage(client *redis.Client) storage.RefreshSessionInterface {
	return &redisRefreshSessions{client: client}
}

func (s *redisRefreshSessions) Create(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash string,
	expiresAt time.Time,
) error {
	ttl := time.Until(expiresAt).Milliseconds()
	if ttl <= 0 {
		return apperrors.ErrRefreshSessionNotFound
	}

	script := redis.NewScript(`
		redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[3])
		redis.call('SADD', KEYS[2], ARGV[2])
		redis.call('PEXPIRE', KEYS[2], ARGV[3])
		return 1
	`)
	return script.Run(ctx, s.client, []string{
		tokenKeyPrefix + tokenHash,// KEYS[1]
		userKeyPrefix + userID.String(),//KEYS[2]
	}, 
		userID.String(), //ARGV[1]
	 	tokenHash,//ARGV[2]
	  	ttl,//ARGV[3]
	  ).Err()
}

func (s *redisRefreshSessions) Get(
	ctx context.Context,
	tokenHash string,
) (*entity.RefreshSession, error) {
	tokenKey := tokenKeyPrefix + tokenHash
	userIDValue, err := s.client.Get(ctx, tokenKey).Result()
	if errors.Is(err, redis.Nil) {
		return nil, apperrors.ErrRefreshSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(userIDValue)
	if err != nil {
		return nil, err
	}
	ttl, err := s.client.PTTL(ctx, tokenKey).Result()
	if err != nil {
		return nil, err
	}
	if ttl <= 0 {
		return nil, apperrors.ErrRefreshSessionNotFound
	}

	return &entity.RefreshSession{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(ttl),
	}, nil
}

func (s *redisRefreshSessions) Revoke(ctx context.Context, tokenHash string) error {
	script := redis.NewScript(`
		local userID = redis.call('GET', KEYS[1])
		if not userID then
			return 0
		end
		redis.call('DEL', KEYS[1])
		redis.call('SREM', ARGV[1] .. userID, ARGV[2])
		return 1
	`)
	result, err := script.Run(ctx, s.client, []string{tokenKeyPrefix + tokenHash}, userKeyPrefix, tokenHash).Int()
	if err != nil {
		return err
	}
	if result == 0 {
		return apperrors.ErrRefreshSessionNotFound
	}
	return nil
}

func (s *redisRefreshSessions) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	script := redis.NewScript(`
		local hashes = redis.call('SMEMBERS', KEYS[1])
		for _, hash in ipairs(hashes) do
			redis.call('DEL', ARGV[1] .. hash)
		end
		redis.call('DEL', KEYS[1])
		return #hashes
	`)
	return script.Run(ctx, s.client, []string{userKeyPrefix + userID.String()}, tokenKeyPrefix).Err()
}

func (s *redisRefreshSessions) Rotate(
	ctx context.Context,
	oldTokenHash string,
	userID uuid.UUID,
	newTokenHash string,
	expiresAt time.Time,
) error {
	ttl := time.Until(expiresAt).Milliseconds()
	if ttl <= 0 {
		return apperrors.ErrRefreshSessionNotFound
	}

	script := redis.NewScript(`
		local currentUserID = redis.call('GET', KEYS[1])
		if currentUserID ~= ARGV[1] then
			return 0
		end
		if redis.call('EXISTS', KEYS[2]) == 1 then
			return redis.error_reply('refresh token collision')
		end
		redis.call('DEL', KEYS[1])
		redis.call('SREM', KEYS[3], ARGV[2])
		redis.call('SET', KEYS[2], ARGV[1], 'PX', ARGV[4])
		redis.call('SADD', KEYS[3], ARGV[3])
		redis.call('PEXPIRE', KEYS[3], ARGV[4])
		return 1
	`)
	result, err := script.Run(ctx, s.client, []string{
		tokenKeyPrefix + oldTokenHash,
		tokenKeyPrefix + newTokenHash,
		userKeyPrefix + userID.String(),
	}, userID.String(), oldTokenHash, newTokenHash, ttl).Int()
	if err != nil {
		return err
	}
	if result == 0 {
		return apperrors.ErrRefreshSessionNotFound
	}
	return nil
}