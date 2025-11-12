package middleware

import (
	"encoding/json"
	"fiber-di-server-template/internal/utils"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"time"
)

func NewLoggerMiddleware(app *fiber.App, log *zap.Logger) {
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		//reqHeaders := c.GetReqHeaders()
		err := c.Next()
		body := c.Body()

		//responseHeaders := c.GetRespHeaders()

		latency := time.Since(start)
		var responseBody *utils.Response
		if c.Response().StatusCode() >= fiber.StatusBadRequest {
			byteBody := c.Response().Body()
			if err = json.Unmarshal(byteBody, &responseBody); err != nil {
				responseBody = nil
			} else {
				err = fmt.Errorf("%s", responseBody.ErrorMessage)
			}
		}

		level := zap.DebugLevel
		if err != nil {
			level = zap.InfoLevel
		}

		log.Log(level, "",
			zap.Error(err),
			zap.String("method", c.Method()),
			zap.Int("status", c.Response().StatusCode()),
			zap.String("path", c.Path()),
			zap.String("IP", c.IP()),
			zap.String("userAgent", c.Get("User-Agent")),
			zap.Any("params", c.AllParams()),
			zap.Any("queries", c.Queries()),
			zap.String("body", string(body)),
			zap.Any("response_body", responseBody),
			zap.Duration("latency", latency),
			//zap.Any("request", reqHeaders),
			//zap.Any("response", responseHeaders),
		)

		return err
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
}

var Module = fx.Options(
	fx.Invoke(NewLoggerMiddleware),
)
