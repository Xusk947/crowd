package auth

import (
	"context"
	"strings"

	db "fiber-di-server-template/db/gen/queries.go"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type APITokenMiddleware func(*fiber.Ctx) error

type APITokenValidator struct {
	log     *zap.Logger
	queries *db.Queries
}

func NewAPITokenValidator(log *zap.Logger, queries *db.Queries) *APITokenValidator {
	return &APITokenValidator{
		log:     log,
		queries: queries,
	}
}

func (v *APITokenValidator) Middleware() APITokenMiddleware {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			authHeader = c.Get("X-API-Key")
		}

		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "missing API token",
			})
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		token = strings.TrimPrefix(token, "ApiKey ")
		token = strings.TrimSpace(token)

		apiToken, err := v.queries.GetApiTokenByToken(context.Background(), token)
		if err != nil {
			if err == pgx.ErrNoRows {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error":   "invalid or expired API token",
				})
			}
			v.log.Error("Failed to validate API token", zap.Error(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error":   "internal server error",
			})
		}

		go func() {
			if err := v.queries.UpdateApiTokenLastUsed(context.Background(), apiToken.ID); err != nil {
				v.log.Error("Failed to update token last used", zap.Error(err))
			}
		}()

		c.Locals("token_id", apiToken.ID)
		c.Locals("wallet_id", apiToken.WalletID)

		return c.Next()
	}
}
