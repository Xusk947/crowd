package mcp_discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

func (c *Controller) registerSearchAPIsTool() {
	c.mcpServer.AddTool(
		mcp.Tool{
			Name:        "search_apis",
			Description: "Search for APIs using semantic search. Use natural language to describe what you need (e.g., 'weather forecast', 'crypto prices', 'image generation'). The AI will find relevant APIs even if the exact words don't match.",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Natural language search query describing the API you need",
					},
					"limit": map[string]interface{}{
						"type":        "number",
						"description": "Maximum number of results to return (default: 10, max: 100)",
					},
				},
				Required: []string{"query"},
			},
		},
		c.handleSearchAPIsTool,
	)
}

func (c *Controller) handleSearchAPIsTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Query string  `json:"query"`
		Limit float64 `json:"limit"`
	}

	argsBytes, err := json.Marshal(request.Params.Arguments)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
	}
	if err := json.Unmarshal(argsBytes, &args); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid arguments: %v", err)), nil
	}

	if args.Query == "" {
		return mcp.NewToolResultError("query parameter is required"), nil
	}

	limit := int32(10)
	if args.Limit > 0 {
		limit = int32(args.Limit)
		if limit > 100 {
			limit = 100
		}
	}

	c.log.Info("Searching APIs with semantic search",
		zap.String("query", args.Query),
		zap.Int32("limit", limit))

	apis, err := c.coreService.SearchAPIs(ctx, args.Query, limit)
	if err != nil {
		c.log.Error("Semantic search failed, falling back to regular search", zap.Error(err))

		allAPIs, err := c.coreService.GetAPIs(ctx, 100, 0)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to search APIs: %v", err)), nil
		}

		query := strings.ToLower(args.Query)
		var filteredAPIs []map[string]interface{}

		for _, api := range allAPIs {
			if matchesQuery(api, query) {
				apiDetail, err := c.coreService.GetAPIDetail(ctx, api.ID)
				if err != nil {
					continue
				}
				filteredAPIs = append(filteredAPIs, convertAPIDetailToMap(apiDetail))
				if len(filteredAPIs) >= int(limit) {
					break
				}
			}
		}

		resultJSON, err := json.MarshalIndent(map[string]interface{}{
			"total": len(filteredAPIs),
			"query": args.Query,
			"apis":  filteredAPIs,
		}, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal results: %v", err)), nil
		}

		return mcp.NewToolResultText(string(resultJSON)), nil
	}

	var semanticResults []map[string]interface{}
	for _, api := range apis {
		apiDetail, err := c.coreService.GetAPIDetail(ctx, api.ID)
		if err != nil {
			c.log.Warn("Failed to get API detail", zap.Error(err))
			continue
		}
		semanticResults = append(semanticResults, convertAPIDetailToMap(apiDetail))
	}

	resultJSON, err := json.MarshalIndent(map[string]interface{}{
		"total": len(semanticResults),
		"query": args.Query,
		"apis":  semanticResults,
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal results: %v", err)), nil
	}

	return mcp.NewToolResultText(string(resultJSON)), nil
}
