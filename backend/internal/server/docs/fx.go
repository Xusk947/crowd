package docs

import "go.uber.org/fx"

var Module = fx.Options(
	fx.Invoke(
		fx.Annotate(NewController, fx.As(new(IController))),
	),
)
