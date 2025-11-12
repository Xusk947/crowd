package apikeys

import (
	"fiber-di-server-template/internal/pkg/logger"
	"fiber-di-server-template/internal/server/auth"
	"fiber-di-server-template/internal/utils"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

type IController interface{}

type Controller struct {
	Service IService
}

func NewController(service IService, log *zap.Logger, api fiber.Router, middleware auth.JWTMiddleware) IController {
	c := &Controller{Service: service}

	route := api.Group("/apikeys")
	route.Use(middleware)

	route.Post("/", c.CreateAPIKey)
	route.Get("/", c.GetAPIKeys)
	route.Delete("/:id", c.DeleteAPIKey)
	route.Get("/:id/logs", c.GetAPIKeyLogs)

	log.Info("ℹ️ API Keys module initialized")

	return c
}

// CreateAPIKey godoc
// @Summary Create new API key
// @Description Create a new API key for the authenticated wallet
// @Tags API Keys
// @Accept json
// @Produce json
// @Param request body CreateAPIKeyRequest true "API key creation data"
// @Success 201 {object} utils.Response{data=APIKeyResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /apikeys [post]
func (c *Controller) CreateAPIKey(ctx *fiber.Ctx) error {
	var req CreateAPIKeyRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
	}

	logger.Log.Debug("api", zap.Any("data", req))

	walletID := ctx.Locals("wallet_id").(pgtype.UUID)

	apiKey, err := c.Service.CreateAPIKey(ctx.Context(), walletID, req)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, fmt.Errorf("failed to create API key: %w", err))
	}

	return utils.FromData(ctx, fiber.StatusCreated, apiKey)
}

// GetAPIKeys godoc
// @Summary Get all API keys
// @Description Get all API keys for the authenticated wallet
// @Tags API Keys
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]APIKeyResponse}
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /apikeys [get]
func (c *Controller) GetAPIKeys(ctx *fiber.Ctx) error {
	walletID := ctx.Locals("wallet_id").(pgtype.UUID)

	apiKeys, err := c.Service.GetAPIKeys(ctx.Context(), walletID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, fmt.Errorf("failed to get API keys: %w", err))
	}

	return utils.FromData(ctx, fiber.StatusOK, apiKeys)
}

// DeleteAPIKey godoc
// @Summary Delete API key
// @Description Delete an API key owned by the authenticated wallet
// @Tags API Keys
// @Accept json
// @Produce json
// @Param id path string true "API Key ID (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /apikeys/{id} [delete]
func (c *Controller) DeleteAPIKey(ctx *fiber.Ctx) error {
	var tokenID pgtype.UUID
	if err := tokenID.Scan(ctx.Params("id")); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid token ID: %w", err))
	}

	walletID := ctx.Locals("wallet_id").(pgtype.UUID)

	if err := c.Service.DeleteAPIKey(ctx.Context(), walletID, tokenID); err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, fmt.Errorf("failed to delete API key: %w", err))
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

// GetAPIKeyLogs godoc
// @Summary Get API key usage logs
// @Description Get usage logs for a specific API key
// @Tags API Keys
// @Accept json
// @Produce json
// @Param id path string true "API Key ID (UUID)"
// @Param limit query int false "Number of items to return (default: 50)"
// @Param offset query int false "Number of items to skip (default: 0)"
// @Success 200 {object} utils.Response{data=[]APIKeyLogResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /apikeys/{id}/logs [get]
func (c *Controller) GetAPIKeyLogs(ctx *fiber.Ctx) error {
	var tokenID pgtype.UUID
	if err := tokenID.Scan(ctx.Params("id")); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid token ID: %w", err))
	}

	limit := ctx.QueryInt("limit", 50)
	offset := ctx.QueryInt("offset", 0)

	logs, err := c.Service.GetAPIKeyLogs(ctx.Context(), tokenID, int32(limit), int32(offset))
	if err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, fmt.Errorf("failed to get API key logs: %w", err))
	}

	return utils.FromData(ctx, fiber.StatusOK, logs)
}
