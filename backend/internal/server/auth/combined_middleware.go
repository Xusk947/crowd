package auth

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// CombinedAuthMiddleware accepts both JWT and API Token authentication
type CombinedAuthMiddleware struct {
	handler fiber.Handler
}

func (c *CombinedAuthMiddleware) Handler() fiber.Handler {
	return c.handler
}

func NewCombinedAuthMiddleware(log *zap.Logger, jwtMiddleware JWTMiddleware, apiTokenValidator *APITokenValidator) *CombinedAuthMiddleware {
	handler := func(c *fiber.Ctx) error {
		// Try API Token first (for AI agents)
		authHeader := c.Get("Authorization")
		xApiKey := c.Get("X-API-Key")

		log.Debug("X-API-Key", zap.Any("key", xApiKey))

		// Check if it's an API token
		if xApiKey != "" || (authHeader != "" && (len(authHeader) > 7 && authHeader[:7] == "ApiKey ")) {
			// Use API Token middleware
			return apiTokenValidator.Middleware()(c)
		}

		// Otherwise, try JWT (for regular users)
		if authHeader != "" && len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			// Could be JWT or API token starting with "Bearer"
			// Try JWT first
			jwtErr := jwtMiddleware(c)
			if jwtErr == nil {
				return nil
			}

			// If JWT failed, try API token
			apiErr := apiTokenValidator.Middleware()(c)
			if apiErr == nil {
				return nil
			}

			// Both failed - return JWT error (more common)
			return jwtErr
		}

		// No auth header at all
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "missing authentication (provide JWT or API Key)",
		})
	}

	return &CombinedAuthMiddleware{handler: handler}
}
