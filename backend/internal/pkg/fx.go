package pkg

import (
	"fiber-di-server-template/internal/pkg/config"
	"fiber-di-server-template/internal/pkg/cors"
	"fiber-di-server-template/internal/pkg/database"
	"fiber-di-server-template/internal/pkg/embeddings"
	"fiber-di-server-template/internal/pkg/logger"
	pkgmcp "fiber-di-server-template/internal/pkg/mcp"
	"fiber-di-server-template/internal/pkg/middleware"
	"fiber-di-server-template/internal/pkg/openai"
	pkgredis "fiber-di-server-template/internal/pkg/redis"
	"fiber-di-server-template/internal/pkg/server"
	"fiber-di-server-template/internal/pkg/solana"
	"fiber-di-server-template/internal/pkg/swagger"
	"fiber-di-server-template/internal/pkg/x402"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

var Module = fx.Options(
	config.Module,
	logger.Module,
	fx.WithLogger(func(log *zap.Logger, cfg *config.Config) fxevent.Logger {
		if cfg.Server.Production {
			return &fxevent.ZapLogger{Logger: log.Named("fx").WithOptions(zap.IncreaseLevel(zap.ErrorLevel))}
		}
		return &fxevent.ZapLogger{Logger: log.Named("fx").WithOptions(zap.IncreaseLevel(zap.WarnLevel))}
	}),
	database.Module,
	pkgredis.Module,
	pkgmcp.Module,
	solana.Module,
	openai.Module,
	embeddings.Module,
	x402.Module,
	server.Module,
	middleware.Module,
	cors.Module,
	swagger.Module,
)
