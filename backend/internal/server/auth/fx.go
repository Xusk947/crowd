package auth

import "go.uber.org/fx"

var Module = fx.Options(
	fx.Provide(
		fx.Annotate(NewRepository, fx.As(new(IRepository))),
		fx.Annotate(NewNonceStore, fx.As(new(NonceStore))),
		fx.Annotate(NewService, fx.As(new(IService))),
		NewJWTMiddleware,
		NewAPITokenValidator,
		NewCombinedAuthMiddleware,
	),
	fx.Invoke(
		fx.Annotate(NewController, fx.As(new(IController))),
	),
)
