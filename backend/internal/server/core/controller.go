package core

import (
	"fmt"
	"strings"

	"fiber-di-server-template/internal/server/auth"
	"fiber-di-server-template/internal/utils"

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

	route := api.Group("/core")

	// Public routes
	route.Get("/apis", c.GetAPIs)
	route.Get("/apis/:id", c.GetAPI)

	// Protected routes
	protected := route.Use(middleware)
	protected.Post("/apis", c.CreateAPI)
	protected.Get("/apis/my", c.GetMyAPIs)
	protected.Get("/apis/:id/check-ownership", c.CheckAPIOwnership)
	protected.Put("/apis/:id", c.UpdateAPI)
	protected.Delete("/apis/:id", c.DeleteAPI)

	log.Info("ℹ️ Core module initialized")

	return c
}

// CreateAPI godoc
// @Summary Create new API
// @Description Create a new API entry with the authenticated user as owner
// @Tags Core
// @Accept json
// @Produce json
// @Param request body CreateAPIRequest true "API creation data"
// @Success 201 {object} utils.Response{data=apiResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis [post]
func (c *Controller) CreateAPI(ctx *fiber.Ctx) error {
	var req CreateAPIRequest
	if err := ctx.BodyParser(&req); err != nil {
		customErr := fmt.Errorf("error while parsing request: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	ownerID := ctx.Locals("wallet_id").(pgtype.UUID)

	api, err := c.Service.CreateAPI(ctx.Context(), ownerID, req)
	if err != nil {
		customErr := fmt.Errorf("error while creating api: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	return utils.FromData(ctx, fiber.StatusCreated, apiToResponse(api))
}

// GetAPIs godoc
// @Summary Get list of APIs or search semantically
// @Description Get a paginated list of all APIs ordered by creation date (newest first). If 'query' parameter is provided, performs semantic search using AI embeddings. Maximum limit is 100 items per request for infinite scroll support
// @Tags Core
// @Accept json
// @Produce json
// @Param query query string false "Search query for semantic search (e.g., 'weather apis', 'image generation')"
// @Param limit query int false "Number of items to return (default: 100 for list, 10 for search, max: 100)"
// @Param offset query int false "Number of items to skip (default: 0, only for list without query)"
// @Success 200 {object} utils.Response{data=[]apiResponse}
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /core/apis [get]
func (c *Controller) GetAPIs(ctx *fiber.Ctx) error {
	query := ctx.Query("query", "")
	limit := ctx.QueryInt("limit", 100)
	offset := ctx.QueryInt("offset", 0)

	// If query provided - use semantic search
	if query != "" {
		if limit <= 0 || limit > 100 {
			limit = 10
		}

		searchResults, err := c.Service.SearchAPIs(ctx.Context(), query, int32(limit))

		// If semantic search fails - fallback to text search (like in MCP)
		if err != nil {
			// Fallback: get all APIs and filter by name/description
			allAPIs, fallbackErr := c.Service.GetAPIs(ctx.Context(), 100, 0)
			if fallbackErr != nil {
				customErr := fmt.Errorf("error while searching apis: %w", fallbackErr)
				return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
			}

			var res []apiResponse
			queryLower := strings.ToLower(query)

			for _, api := range allAPIs {
				// matchesQuery logic from MCP
				if strings.Contains(strings.ToLower(api.Name), queryLower) ||
					strings.Contains(strings.ToLower(api.Description), queryLower) {
					res = append(res, apiToResponse(api))
					if len(res) >= limit {
						break
					}
					continue
				}
				
				// Check tags
				for _, tag := range api.Tags {
					if strings.Contains(strings.ToLower(tag), queryLower) {
						res = append(res, apiToResponse(api))
						break
					}
				}
				
				if len(res) >= limit {
					break
				}
			}

			return utils.FromData(ctx, fiber.StatusOK, res)
		}

		var res []apiResponse
		for _, api := range searchResults {
			var docURL *string
			if api.DocumentationUrl.Valid {
				docURL = &api.DocumentationUrl.String
			}

			var authT *string
			if api.AuthType.Valid {
				authT = &api.AuthType.String
			}

			var authH *string
			if api.AuthHeaderName.Valid {
				authH = &api.AuthHeaderName.String
			}

			var authV *string
			if api.AuthValue.Valid {
				authV = &api.AuthValue.String
			}

			res = append(res, apiResponse{
				ID:               api.ID,
				OwnerWalletID:    api.OwnerWalletID,
				Name:             api.Name,
				Description:      api.Description,
				BaseUrl:          api.BaseUrl,
				DocumentationUrl: docURL,
				AuthType:         authT,
				AuthValue:        authV,
				AuthHeaderName:   authH,
				Tags:             api.Tags,
				IsRealOwner:      api.IsRealOwner.Bool,
				CreatedAt:        api.CreatedAt.Time,
				UpdatedAt:        api.UpdatedAt.Time,
			})
		}

		return utils.FromData(ctx, fiber.StatusOK, res)
	}

	// Otherwise - regular list
	apis, err := c.Service.GetAPIs(ctx.Context(), int32(limit), int32(offset))
	if err != nil {
		customErr := fmt.Errorf("error while getting apis: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	var res []apiResponse
	for _, api := range apis {
		res = append(res, apiToResponse(api))
	}

	return utils.FromData(ctx, fiber.StatusOK, res)
}

// GetAPI godoc
// @Summary Get API by ID with full details
// @Description Get detailed information about a specific API including all methods, parameters and responses
// @Tags Core
// @Accept json
// @Produce json
// @Param id path string true "API ID (UUID)"
// @Success 200 {object} utils.Response{data=apiDetailResponse}
// @Failure 400 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis/{id} [get]
func (c *Controller) GetAPI(ctx *fiber.Ctx) error {
	var apiID pgtype.UUID
	if err := apiID.Scan(ctx.Params("id")); err != nil {
		customErr := fmt.Errorf("invalid api id: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	apiDetail, err := c.Service.GetAPIDetail(ctx.Context(), apiID)
	if err != nil {
		customErr := fmt.Errorf("get api error: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	return utils.FromData(ctx, fiber.StatusOK, apiDetailToResponse(apiDetail))
}

// GetMyAPIs godoc
// @Summary Get my APIs
// @Description Get all APIs owned by the authenticated user
// @Tags Core
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]apiResponse}
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis/my [get]
func (c *Controller) GetMyAPIs(ctx *fiber.Ctx) error {
	ownerID := ctx.Locals("wallet_id").(pgtype.UUID)

	apis, err := c.Service.GetMyAPIs(ctx.Context(), ownerID)
	if err != nil {
		customErr := fmt.Errorf("get APIs error: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	var res []apiResponse
	for _, api := range apis {
		res = append(res, apiToResponse(api))
	}

	return utils.FromData(ctx, fiber.StatusOK, res)
}

// UpdateAPI godoc
// @Summary Update API
// @Description Update an existing API owned by the authenticated user
// @Tags Core
// @Accept json
// @Produce json
// @Param id path string true "API ID (UUID)"
// @Param request body UpdateAPIRequest true "API update data"
// @Success 200 {object} utils.Response{data=apiResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis/{id} [put]
func (c *Controller) UpdateAPI(ctx *fiber.Ctx) error {
	var apiID pgtype.UUID
	if err := apiID.Scan(ctx.Params("id")); err != nil {
		customErr := fmt.Errorf("invalid API ID: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	var req UpdateAPIRequest
	if err := ctx.BodyParser(&req); err != nil {
		customErr := fmt.Errorf("body parser error: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	ownerID := ctx.Locals("wallet_id").(pgtype.UUID)

	api, err := c.Service.UpdateAPI(ctx.Context(), ownerID, apiID, req)
	if err != nil {
		customErr := fmt.Errorf("error while updateing api: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	return utils.FromData(ctx, fiber.StatusOK, apiToResponse(api))
}

// DeleteAPI godoc
// @Summary Delete API
// @Description Delete an API owned by the authenticated user
// @Tags Core
// @Accept json
// @Produce json
// @Param id path string true "API ID (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis/{id} [delete]
func (c *Controller) DeleteAPI(ctx *fiber.Ctx) error {
	var apiID pgtype.UUID
	if err := apiID.Scan(ctx.Params("id")); err != nil {
		customErr := fmt.Errorf("api scanning error: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	ownerID := ctx.Locals("wallet_id").(pgtype.UUID)

	if err := c.Service.DeleteAPI(ctx.Context(), ownerID, apiID); err != nil {
		customErr := fmt.Errorf("error while deleting api: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

// CheckAPIOwnership godoc
// @Summary Check if wallet is API owner
// @Description Check if the authenticated wallet is the owner of the specified API
// @Tags Core
// @Accept json
// @Produce json
// @Param id path string true "API ID (UUID)"
// @Success 200 {object} utils.Response{data=CheckOwnershipResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security ApiKeyAuth
// @Router /core/apis/{id}/check-ownership [get]
func (c *Controller) CheckAPIOwnership(ctx *fiber.Ctx) error {
	var apiID pgtype.UUID
	if err := apiID.Scan(ctx.Params("id")); err != nil {
		customErr := fmt.Errorf("invalid API ID: %w", err)
		return utils.FromError(ctx, fiber.StatusBadRequest, customErr)
	}

	ownerID := ctx.Locals("wallet_id").(pgtype.UUID)

	isOwner, err := c.Service.CheckAPIOwnership(ctx.Context(), ownerID, apiID)
	if err != nil {
		customErr := fmt.Errorf("error while checking ownership: %w", err)
		return utils.FromError(ctx, fiber.StatusInternalServerError, customErr)
	}

	return utils.FromData(ctx, fiber.StatusOK, CheckOwnershipResponse{IsOwner: isOwner})
}
