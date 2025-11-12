package redis

import (
	"context"
	"fiber-di-server-template/internal/pkg/config"
	"go.uber.org/fx"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func NewRedisClient(cfg *config.Config, log *zap.Logger) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Address,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	log.Info("✅ Redis connected", zap.String("address", cfg.Redis.Address))
	return client
}

var Module = fx.Options(
	fx.Provide(NewRedisClient),
)
