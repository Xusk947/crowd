package mcp

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/jackc/pgx/v5/pgtype"
	"net/http"
	"time"

	"fiber-di-server-template/internal/pkg/config"

	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Server struct {
	log         *zap.Logger
	cfg         *config.Config
	mcp         *mcpserver.MCPServer
	httpHandler http.Handler
	adaptor     fiber.Handler
}

func NewDefaultServer(log *zap.Logger, cfg *config.Config) *Server {
	return NewServer(log, cfg, "api-mcp", cfg.MCP.Endpoint)
}

func NewServer(log *zap.Logger, cfg *config.Config, name string, endpoint string) *Server {
	s := &Server{log: log.Named(name), cfg: cfg}

	// Create core MCP server
	s.mcp = mcpserver.NewMCPServer(
		name,
		"1.0.0",
		mcpserver.WithResourceCapabilities(true, false),
		mcpserver.WithLogging(),
		mcpserver.WithToolCapabilities(true),
		mcpserver.WithElicitation(),
	)

	// Create HTTP transport with options
	// Use configured endpoint path
	opts := []mcpserver.StreamableHTTPOption{
		mcpserver.WithEndpointPath(endpoint),
	}
	if cfg.MCP.StateLess {
		opts = append(opts, mcpserver.WithStateLess(true))
	}
	if cfg.MCP.DisableStreaming {
		opts = append(opts, mcpserver.WithDisableStreaming(true))
	}
	if cfg.MCP.HeartbeatSeconds > 0 {
		opts = append(opts, mcpserver.WithHeartbeatInterval(time.Duration(cfg.MCP.HeartbeatSeconds)*time.Second))
	}
	baseHandler := mcpserver.NewStreamableHTTPServer(s.mcp, opts...)
	s.httpHandler = s.wrapHTTPHandler(baseHandler)

	s.log.Info("ℹ️ MCP server constructed",
		zap.String("endpoint", cfg.MCP.Endpoint),
	)

	s.adaptor = adaptor.HTTPHandler(s.httpHandler)
	return s
}

func (s *Server) Handler(c *fiber.Ctx) error {
	// Pass wallet_id through custom headers so MCP handlers can access them
	if walletID, ok := c.Locals("wallet_id").(pgtype.UUID); ok {
		c.Request().Header.Set("X-Internal-Wallet-ID", walletID.String())
	}

	return s.adaptor(c)
}

func (s *Server) Cors() fiber.Handler {
	origins := "http://127.0.0.1,http://127.0.0.1:3000,http://127.0.0.1:6274,http://localhost,http://localhost:3000,http://localhost:6274"

	if s.cfg.Server.Production {
		origins = "*" // Allow all origins in production (or configure specific domains)
	}

	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowCredentials: true,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Mcp-Session-Id,Mcp-Protocol-Version,Authorization,Content-Type,X-API-Key,X-PAYMENT,Origin,Accept",
		ExposeHeaders:    "Mcp-Session-Id,Mcp-Protocol-Version,X-API-Key,X-PAYMENT",
		MaxAge:           86400,
	})
}

// AddResource allows other modules to register MCP resources
func (s *Server) AddResource(resource mcp.Resource, handler mcpserver.ResourceHandlerFunc) {
	s.mcp.AddResource(resource, handler)
}

func (s *Server) AddTool(tool mcp.Tool, handler mcpserver.ToolHandlerFunc) {
	wrappedHandler := s.wrapToolHandler(handler)
	s.mcp.AddTool(tool, wrappedHandler)
}

func (s *Server) wrapHTTPHandler(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract wallet_id from header and inject into request context
		if walletIDStr := r.Header.Get("X-Internal-Wallet-ID"); walletIDStr != "" {
			var walletID pgtype.UUID
			if err := walletID.Scan(walletIDStr); err == nil {
				ctx := context.WithValue(r.Context(), "wallet_id", walletID)
				r = r.WithContext(ctx)
				s.log.Debug("Injected wallet_id into MCP context",
					zap.String("wallet_id", walletID.String()))
			}
		}
		handler.ServeHTTP(w, r)
	})
}

func (s *Server) wrapToolHandler(handler mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Context should already have wallet_id from HTTP middleware
		if walletID, ok := ctx.Value("wallet_id").(pgtype.UUID); ok {
			s.log.Debug("Tool handler received wallet_id",
				zap.String("wallet_id", walletID.String()),
				zap.String("tool", request.Params.Name))
		} else {
			s.log.Debug("Tool handler missing wallet_id",
				zap.String("tool", request.Params.Name))
		}

		return handler(ctx, request)
	}
}

// HTTPHandler returns the http.Handler for integration with Fiber
func (s *Server) HTTPHandler() http.Handler {
	return s.httpHandler
}

// GetMCPServer returns the underlying MCP server instance
func (s *Server) GetMCPServer() *mcpserver.MCPServer {
	return s.mcp
}

var Module = fx.Options(
	fx.Provide(NewDefaultServer),
)
