package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	NoncePrefix = "auth:nonce:"
	NonceTTL    = 5 * time.Minute
)

type NonceStore interface {
	StoreNonce(ctx context.Context, nonce string) error
	ValidateAndConsumeNonce(ctx context.Context, nonce string) error
}

type RedisNonceStore struct {
	client *redis.Client
}

func NewNonceStore(client *redis.Client) NonceStore {
	return &RedisNonceStore{
		client: client,
	}
}

func (s *RedisNonceStore) StoreNonce(ctx context.Context, nonce string) error {
	key := NoncePrefix + nonce

	err := s.client.Set(ctx, key, "1", NonceTTL).Err()
	if err != nil {
		return fmt.Errorf("failed to store nonce: %w", err)
	}

	return nil
}

func (s *RedisNonceStore) ValidateAndConsumeNonce(ctx context.Context, nonce string) error {
	key := NoncePrefix + nonce

	deleted, err := s.client.Del(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to consume nonce: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("nonce is invalid, expired, or already used")
	}

	return nil
}
