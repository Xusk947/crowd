package server

import (
	"fiber-di-server-template/internal/server/apikeys"
	"fiber-di-server-template/internal/server/auth"
	"fiber-di-server-template/internal/server/core"
	"fiber-di-server-template/internal/server/docs"
	"fiber-di-server-template/internal/server/mcp"
	"fiber-di-server-template/internal/server/mcp_discovery"
	"go.uber.org/fx"
)

var Module = fx.Options(
	auth.Module,
	core.Module,
	docs.Module,
	mcp.Module,
	apikeys.Module,
	mcp_discovery.Module,
)
