package cors

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"go.uber.org/fx"
)

func NewCORS(app *fiber.App) {
	cfg := cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-API-Key,X-Custom-Auth-Headers,MCP-Session-Id,MCP-Protocol-Version",
		AllowCredentials: false,
		ExposeHeaders:    "Content-Length",
		MaxAge:           86400,
	}

	app.Use(cors.New(cfg))
}

var Module = fx.Module(
	"cors",
	fx.Invoke(NewCORS),
)
