package docs

import (
	"context"
	"fiber-di-server-template/internal/pkg/config"
	pkgmcp "fiber-di-server-template/internal/pkg/mcp"
	"fiber-di-server-template/internal/utils"
	"fiber-di-server-template/internal/utils/openapi"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type IController interface {
	GetAPIDocumentation(c *fiber.Ctx) error
	GetAPIDocumentationTOON(c *fiber.Ctx) error
}

type Controller struct {
	log            *zap.Logger
	swaggerPath    string
	cachedMarkdown string
	cachedTOON     string
	mcpServer      *pkgmcp.Server
	cfg            *config.Config
}

func NewController(log *zap.Logger, api fiber.Router, cfg *config.Config) IController {
	c := &Controller{
		log:         log,
		swaggerPath: "./docs/swagger.json",
		cfg:         cfg,
	}

	// Create own MCP server for docs
	c.mcpServer = pkgmcp.NewServer(log.Named("mcp-docs"), cfg, "api-docs", "/docs/mcp")

	c.registerResources()

	// HTTP endpoints
	route := api.Group("/docs")
	route.Get("/md", c.GetAPIDocumentation)
	route.Get("/toon", c.GetAPIDocumentationTOON)

	// MCP endpoint
	mcpRoute := api.Group("/docs/mcp")
	mcpRoute.Use(c.mcpServer.Cors())
	mcpRoute.All("/*", c.mcpServer.Handler)

	log.Info("ℹ️ DOCS module initialized (with MCP server)")

	return c
}

func (c *Controller) registerResources() {
	markdownResource := mcp.NewResource(
		"api://docs/markdown",
		"API Documentation (Markdown)",
		mcp.WithResourceDescription("Complete API documentation in Markdown format for human-readable consumption"),
		mcp.WithMIMEType("text/markdown"),
	)

	c.mcpServer.AddResource(markdownResource, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		markdown, err := openapi.ConvertOpenAPIToMarkdown(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to convert OpenAPI to Markdown", zap.Error(err))
			return nil, fmt.Errorf("failed to generate markdown: %w", err)
		}

		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "api://docs/markdown",
				MIMEType: "text/markdown",
				Text:     markdown,
			},
		}, nil
	})

	toonResource := mcp.NewResource(
		"api://docs/toon",
		"API Documentation (TOON)",
		mcp.WithResourceDescription("Complete API documentation in TOON format - token-efficient format for LLMs (30-60% fewer tokens than JSON)"),
		mcp.WithMIMEType("text/plain"),
	)

	c.mcpServer.AddResource(toonResource, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		toon, err := openapi.ConvertOpenAPIToTOON(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to convert OpenAPI to TOON", zap.Error(err))
			return nil, fmt.Errorf("failed to generate TOON: %w", err)
		}

		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "api://docs/toon",
				MIMEType: "text/plain",
				Text:     toon,
			},
		}, nil
	})

	docTool := mcp.NewTool("get swagger api",
		mcp.WithDescription("returns swagger API of whole server to interact with, returns in selected format yaml or markdown (md)"),
		mcp.WithString("format",
			mcp.WithStringEnumItems([]string{"md", "yaml"}),
		),
	)

	c.mcpServer.AddTool(docTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		format := request.GetString("format", "markdown")

		data, err := openapi.ReadSwaggerJSON(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to read swagger file", zap.Error(err))
			return nil, fmt.Errorf("failed to read swagger: %w", err)
		}

		if format == "yaml" {
			return mcp.NewToolResultText(string(data)), nil
		}

		return mcp.NewToolResultText(string(data)), nil
	})

	openapiResource := mcp.NewResource(
		"api://docs/openapi",
		"API Documentation (OpenAPI/Swagger)",
		mcp.WithResourceDescription("Raw OpenAPI/Swagger specification in JSON format"),
		mcp.WithMIMEType("application/json"),
	)

	c.mcpServer.AddResource(openapiResource, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		data, err := openapi.ReadSwaggerJSON(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to read swagger file", zap.Error(err))
			return nil, fmt.Errorf("failed to read swagger: %w", err)
		}

		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "api://docs/openapi",
				MIMEType: "application/json",
				Text:     string(data),
			},
		}, nil
	})

	c.log.Info("ℹ️ MCP Resources registered", zap.Int("count", 3))
}

// GetAPIDocumentation godoc
// @Summary Get API documentation in Markdown format
// @Description Returns the complete API documentation converted from OpenAPI/Swagger to Markdown format for AI consumption
// @Tags MCP
// @Produce text/markdown
// @Success 200 {string} string "API documentation in Markdown format"
// @Failure 500 {object} utils.OpenApiResponse "Internal server error"
// @Router /docs/api-docs [get]
func (c *Controller) GetAPIDocumentation(ctx *fiber.Ctx) error {
	if c.cachedMarkdown == "" {
		markdown, err := openapi.ConvertOpenAPIToMarkdown(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to convert OpenAPI to Markdown", zap.Error(err))
			return ctx.Status(fiber.StatusInternalServerError).JSON(utils.Response{
				Error:        true,
				ErrorMessage: "Failed to generate API documentation",
			})
		}
		c.cachedMarkdown = markdown
	}

	ctx.Set("Content-Type", "text/markdown; charset=utf-8")
	return ctx.SendString(c.cachedMarkdown)
}

// GetAPIDocumentationTOON godoc
// @Summary Get API documentation in TOON format
// @Description Returns the complete API documentation in TOON (Token-Oriented Object Notation) format - a compact format for LLMs that uses 30-60% fewer tokens than JSON
// @Tags MCP
// @Produce text/plain
// @Success 200 {string} string "API documentation in TOON format"
// @Failure 500 {object} utils.OpenApiResponse "Internal server error"
// @Router /docs/api-docs-toon [get]
func (c *Controller) GetAPIDocumentationTOON(ctx *fiber.Ctx) error {
	if c.cachedTOON == "" {
		toon, err := openapi.ConvertOpenAPIToTOON(c.swaggerPath)
		if err != nil {
			c.log.Error("Failed to convert OpenAPI to TOON", zap.Error(err))
			return ctx.Status(fiber.StatusInternalServerError).JSON(utils.Response{
				Error:        true,
				ErrorMessage: "Failed to generate TOON documentation",
			})
		}
		c.cachedTOON = toon
	}

	ctx.Set("Content-Type", "text/plain; charset=utf-8")
	return ctx.SendString(c.cachedTOON)
}
