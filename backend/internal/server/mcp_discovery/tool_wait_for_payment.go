package mcp_discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	db "fiber-di-server-template/db/gen/queries.go"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

func (c *Controller) registerWaitForPaymentTool() {
	c.mcpServer.AddTool(
		mcp.Tool{
			Name:        "wait_for_payment",
			Description: "CRITICAL TOOL: Wait for user payment and get API results. This tool MUST be called immediately after execute_api returns 'payment_required' status. It will: (1) Wait for user to pay via the payment link, (2) Automatically execute the API call after payment confirmed, (3) Return the API results. Without calling this tool, user won't get their API results even if they pay!",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"session_id": map[string]interface{}{
						"type":        "string",
						"description": "Payment session ID from create_payment_request",
					},
					"timeout_seconds": map[string]interface{}{
						"type":        "number",
						"description": "How long to wait for payment (default: 300 seconds / 5 minutes)",
					},
				},
				Required: []string{"session_id"},
			},
		},
		c.handleWaitForPaymentTool,
	)
}

func (c *Controller) handleWaitForPaymentTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		SessionID      string  `json:"session_id"`
		TimeoutSeconds float64 `json:"timeout_seconds"`
	}

	argsBytes, err := json.Marshal(request.Params.Arguments)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
	}
	if err := json.Unmarshal(argsBytes, &args); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid arguments: %v", err)), nil
	}

	var sessionID pgtype.UUID
	if err := sessionID.Scan(args.SessionID); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid session_id: %v", err)), nil
	}

	timeout := 300 * time.Second
	if args.TimeoutSeconds > 0 {
		timeout = time.Duration(args.TimeoutSeconds) * time.Second
	}

	session, err := c.queries.GetPaymentSessionByID(ctx, sessionID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Payment session not found: %v", err)), nil
	}

	if session.Status == "completed" {
		return c.executeAPIAfterPayment(ctx, session)
	}

	if session.Status == "expired" {
		return mcp.NewToolResultError("Payment session has expired"), nil
	}

	if session.Status == "cancelled" {
		return mcp.NewToolResultError("Payment session was cancelled"), nil
	}

	c.log.Info("Waiting for payment",
		zap.String("session_id", args.SessionID),
		zap.Duration("timeout", timeout))

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	timeoutChan := time.After(timeout)

	for {
		select {
		case <-timeoutChan:
			c.log.Warn("Payment timeout",
				zap.String("session_id", args.SessionID))
			
			return mcp.NewToolResultError(fmt.Sprintf(
				"Payment timeout after %.0f seconds. User may still be completing payment. You can try calling wait_for_payment again.",
				timeout.Seconds(),
			)), nil

		case <-ticker.C:
			session, err = c.queries.GetPaymentSessionByID(ctx, sessionID)
			if err != nil {
				continue
			}

			if session.Status == "completed" {
				c.log.Info("Payment completed",
					zap.String("session_id", args.SessionID),
					zap.String("tx_hash", session.TransactionHash.String))
				
				return c.executeAPIAfterPayment(ctx, session)
			}

			if session.Status == "expired" {
				return mcp.NewToolResultError("Payment session expired while waiting"), nil
			}

		case <-ctx.Done():
			return mcp.NewToolResultError("Context cancelled"), nil
		}
	}
}

func (c *Controller) executeAPIAfterPayment(ctx context.Context, session db.CorePaymentSession) (*mcp.CallToolResult, error) {
	method, err := c.coreService.GetMethodByID(ctx, session.MethodID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get method: %v", err)), nil
	}

	api, err := c.coreService.GetAPIByMethodID(ctx, session.MethodID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get API: %v", err)), nil
	}

	var params map[string]string
	if len(session.RequestParams) > 0 {
		var paramsMap map[string]interface{}
		if err := json.Unmarshal(session.RequestParams, &paramsMap); err == nil {
			params = make(map[string]string)
			for k, v := range paramsMap {
				params[k] = fmt.Sprintf("%v", v)
			}
		}
	}

	fullURL := api.BaseUrl + method.Endpoint

	if params != nil {
		for key, value := range params {
			fullURL = strings.Replace(fullURL, "{"+key+"}", value, -1)
		}
	}

	client := &http.Client{Timeout: 30 * time.Second}

	req, err := http.NewRequestWithContext(ctx, method.HttpMethod, fullURL, nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create request: %v", err)), nil
	}

	txHash := ""
	if session.TransactionHash.Valid {
		txHash = session.TransactionHash.String
	}

	c.log.Info("Executing API after payment",
		zap.String("method", method.HttpMethod),
		zap.String("url", fullURL),
		zap.String("tx_hash", txHash))

	resp, err := client.Do(req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("API call failed: %v", err)), nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to read response: %v", err)), nil
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var sessionIDStr string
		if err := session.ID.Scan(&sessionIDStr); err == nil {
			// sessionIDStr now has the UUID string
		}

		txHash := ""
		if session.TransactionHash.Valid {
			txHash = session.TransactionHash.String
		}

		var amountStr string
		if err := session.AmountRequired.Scan(&amountStr); err == nil {
			// amountStr now has the numeric string
		}

		c.log.Info("API call successful after payment",
			zap.String("session_id", sessionIDStr),
			zap.Int("status_code", resp.StatusCode))

		resultJSON, err := json.MarshalIndent(map[string]interface{}{
			"status":           "success",
			"payment_complete": true,
			"transaction_hash": txHash,
			"amount_paid":      amountStr,
			"network":          session.Network,
			"api_response": map[string]interface{}{
				"status_code":  resp.StatusCode,
				"content_type": resp.Header.Get("Content-Type"),
				"body":         string(body),
			},
		}, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal result: %v", err)), nil
		}

		return mcp.NewToolResultText(string(resultJSON)), nil
	}

	return mcp.NewToolResultError(fmt.Sprintf("API returned status %d: %s", resp.StatusCode, string(body))), nil
}
