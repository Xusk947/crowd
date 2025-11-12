package mcp_discovery

import (
	"context"
	"encoding/json"
	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/pkg/config"
	pkgmcp "fiber-di-server-template/internal/pkg/mcp"
	"fiber-di-server-template/internal/pkg/x402"
	"fiber-di-server-template/internal/server/auth"
	"fiber-di-server-template/internal/server/core"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gofiber/fiber/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type IController interface{}

type Controller struct {
	coreService  core.IService
	mcpServer    *pkgmcp.Server
	queries      *db.Queries
	pool         *pgxpool.Pool
	log          *zap.Logger
	cfg          *config.Config
	x402Factory  *x402.Factory
}

func NewController(coreService core.IService, queries *db.Queries, pool *pgxpool.Pool, log *zap.Logger, api fiber.Router, cfg *config.Config, combinedAuth *auth.CombinedAuthMiddleware, x402Factory *x402.Factory) IController {
	c := &Controller{
		coreService: coreService,
		queries:     queries,
		pool:        pool,
		log:         log,
		cfg:         cfg,
		x402Factory: x402Factory,
	}

	c.mcpServer = pkgmcp.NewServer(log.Named("mcp-discovery"), cfg, "api-discovery", "/mcp")

	c.setupMCPResources()
	c.setupMCPTools()

	route := api.Group("/discovery/mcp")
	route.Use(c.mcpServer.Cors())
	route.Use(combinedAuth.Handler())

	route.All("/*", c.mcpServer.Handler)

	webhook := api.Group("/discovery/webhook")
	webhook.Use(c.mcpServer.Cors()) // CORS for frontend payments
	webhook.Post("/payment", c.HandlePaymentWebhook)

	// Solana Pay Transaction Request API
	solanaPay := api.Group("/discovery/pay")
	solanaPay.Use(c.mcpServer.Cors()) // CORS for Solana Pay
	solanaPay.Get("/:session_id", c.HandleSolanaPayTransactionRequest)
	solanaPay.Post("/:session_id/confirm", c.HandleSolanaPayConfirm)

	// HTTP API Execution endpoints for frontend
	execute := api.Group("/discovery/execute")
	execute.Use(c.mcpServer.Cors()) // CORS for frontend
	execute.Post("/:method_id", c.HandleExecuteAPI)
	execute.Get("/wait/:session_id", c.HandleWaitForExecution)

	log.Info("ℹ️ MCP Discovery module initialized")

	return c
}

func (c *Controller) setupMCPResources() {
	c.mcpServer.AddResource(
		mcp.Resource{
			URI:         "api://list",
			Name:        "Available APIs List",
			Description: "List of all available APIs with their methods and pricing",
			MIMEType:    "application/json",
		},
		c.handleListAPIsResource,
	)
}

func (c *Controller) setupMCPTools() {
	c.registerSearchAPIsTool()
	c.registerGetAPIDetailsTool()
	c.registerExecuteAPITool()
	c.registerWaitForPaymentTool()
}

func (c *Controller) handleListAPIsResource(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	apis, err := c.coreService.GetAPIs(ctx, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get APIs: %w", err)
	}

	var result []map[string]interface{}
	for _, api := range apis {
		apiDetail, err := c.coreService.GetAPIDetail(ctx, api.ID)
		if err != nil {
			continue
		}

		result = append(result, convertAPIDetailToMap(apiDetail))
	}

	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal results: %w", err)
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      request.Params.URI,
			MIMEType: "application/json",
			Text:     string(resultJSON),
		},
	}, nil
}
