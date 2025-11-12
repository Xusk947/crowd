package mcp_discovery

import "go.uber.org/fx"

var Module = fx.Options(
	fx.Invoke(
		NewController,
	),
)
