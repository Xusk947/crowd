package mcp

import (
	"fiber-di-server-template/internal/pkg/config"
	pkgmcp "fiber-di-server-template/internal/pkg/mcp"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func NewController(log *zap.Logger, cfg *config.Config, api fiber.Router, mcpServer *pkgmcp.Server) {
	//api.Use("/mcp/*", mcpServer.Cors())
	//api.All("/mcp/*", mcpServer.Handler)
}
