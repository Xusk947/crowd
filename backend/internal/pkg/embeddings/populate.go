package embeddings

import (
	"context"
	"fiber-di-server-template/internal/server/core"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func StartEmbeddingPopulation(lc fx.Lifecycle, coreService core.IService, log *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("🔄 Starting background embedding population")
			go func() {
				if err := coreService.PopulateEmbeddings(context.Background()); err != nil {
					log.Error("Failed to populate embeddings", zap.Error(err))
				} else {
					log.Info("✅ Embedding population completed")
				}
			}()
			return nil
		},
	})
}

var Module = fx.Module(
	"embeddings",
	fx.Invoke(StartEmbeddingPopulation),
)
