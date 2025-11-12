package x402

import (
	"fiber-di-server-template/internal/pkg/config"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func NewX402Factory(cfg *config.Config, log *zap.Logger) *Factory {
	return &Factory{
		config: cfg,
		log:    log.Named("x402"),
	}
}

type Factory struct {
	config *config.Config
	log    *zap.Logger
}

func (f *Factory) CreateMiddleware(network, payTo string) *Middleware {
	x402Config := Config{
		Network:           network,
		Asset:             f.config.X402.Asset,
		PayTo:             payTo,
		FacilitatorURL:    f.config.X402.FacilitatorURL,
		MaxTimeoutSeconds: f.config.X402.MaxTimeoutSeconds,
		Enabled:           f.config.X402.Enabled,
	}

	return NewMiddleware(x402Config, f.log)
}

var Module = fx.Module("x402",
	fx.Provide(
		NewX402Factory,
	),
)
