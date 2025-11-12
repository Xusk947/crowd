package mcp_discovery

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mark3labs/mcp-go/mcp"
)

func (c *Controller) registerGetAPIDetailsTool() {
	c.mcpServer.AddTool(
		mcp.Tool{
			Name:        "get_api_details",
			Description: "Get detailed information about a specific API including all methods, parameters, and responses.",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"api_id": map[string]interface{}{
						"type":        "string",
						"description": "UUID of the API to get details for",
					},
				},
				Required: []string{"api_id"},
			},
		},
		c.handleGetAPIDetailsTool,
	)
}

func (c *Controller) handleGetAPIDetailsTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		APIID string `json:"api_id"`
	}

	argsBytes, err := json.Marshal(request.Params.Arguments)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
	}
	if err := json.Unmarshal(argsBytes, &args); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid arguments: %v", err)), nil
	}

	var apiID pgtype.UUID
	if err := apiID.Scan(args.APIID); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid API ID format: %v", err)), nil
	}

	apiDetail, err := c.coreService.GetAPIDetail(ctx, apiID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get API details: %v", err)), nil
	}

	resultJSON, err := json.MarshalIndent(convertAPIDetailToMap(apiDetail), "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal results: %v", err)), nil
	}

	return mcp.NewToolResultText(string(resultJSON)), nil
}
