package auth

import (
	"errors"
	"fiber-di-server-template/internal/pkg/config"
	"fiber-di-server-template/internal/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

type JWTMiddleware = fiber.Handler

func NewJWTMiddleware(cfg *config.Config) JWTMiddleware {

	jwtSecret := cfg.Auth.JWTSecret

	return func(ctx *fiber.Ctx) error {
		authHeader := ctx.Get("Authorization")
		if authHeader == "" {
			return utils.FromError(ctx, fiber.StatusUnauthorized, errors.New("authorization header required"))
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return utils.FromError(ctx, fiber.StatusUnauthorized, errors.New("invalid authorization header format"))
		}

		token := tokenParts[1]
		claims, err := ValidateToken(token, jwtSecret)
		if err != nil {
			return utils.FromError(ctx, fiber.StatusUnauthorized, errors.New("invalid or expired token"))
		}

		var walletID pgtype.UUID
		if err = walletID.Scan(claims.WalletID); err != nil {
			return utils.FromError(ctx, fiber.StatusUnauthorized, errors.New("invalid wallet id in token"))
		}

		if !walletID.Valid {
			return utils.FromError(ctx, fiber.StatusUnauthorized, errors.New("invalid wallet id in token"))
		}
		ctx.Locals("wallet_id", walletID)
		return ctx.Next()
	}
}
