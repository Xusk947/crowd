package swagger

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func RunSwagger(app *fiber.App, log *zap.Logger) {
	app.Get("/swagger/*", swagger.HandlerDefault)
}

var Module = fx.Options(
	fx.Invoke(RunSwagger),
)
