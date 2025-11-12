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

func (c *Controller) registerExecuteAPITool() {
	c.mcpServer.AddTool(
		mcp.Tool{
			Name:        "execute_api",
			Description: "Execute an API method. CRITICAL WORKFLOW: (1) If FREE - returns API results immediately. (2) If PAID - you MUST follow these steps IN ORDER: (a) Send 'user_message' to user in chat (contains payment link), (b) IMMEDIATELY call 'wait_for_payment' tool with the returned 'session_id'. DO NOT skip wait_for_payment or you won't receive API results!",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"method_id": map[string]interface{}{
						"type":        "string",
						"description": "UUID of the API method to execute",
					},
					"parameters": map[string]interface{}{
						"type":        "object",
						"description": "API method parameters as key-value pairs",
					},
					"headers": map[string]interface{}{
						"type":        "object",
						"description": "Additional HTTP headers for the API call",
					},
					"body": map[string]interface{}{
						"type":        "string",
						"description": "Request body for POST/PUT methods (JSON string)",
					},
				},
				Required: []string{"method_id"},
			},
		},
		c.handleExecuteAPITool,
	)
}

func (c *Controller) handleExecuteAPITool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		MethodID   string            `json:"method_id"`
		Parameters map[string]string `json:"parameters"`
		Headers    map[string]string `json:"headers"`
		Body       string            `json:"body"`
	}

	argsBytes, err := json.Marshal(request.Params.Arguments)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
	}
	if err := json.Unmarshal(argsBytes, &args); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid arguments: %v", err)), nil
	}

	if args.MethodID == "" {
		return mcp.NewToolResultError("method_id is required"), nil
	}

	var methodID pgtype.UUID
	if err := methodID.Scan(args.MethodID); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid method_id format: %v", err)), nil
	}

	method, err := c.coreService.GetMethodByID(ctx, methodID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get method details: %v", err)), nil
	}

	api, err := c.coreService.GetAPIByMethodID(ctx, methodID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get API: %v", err)), nil
	}

	// Check if payment required
	isPaid := method.CallPrice.Int.String() != "0"

	if isPaid {
		// Create payment session
		return c.createPaymentSessionForMethod(ctx, method, api, args.Parameters)
	}

	// Free method - execute directly
	return c.executeAPIMethodDirect(ctx, method, api, args.Parameters, args.Headers, args.Body)
}

func (c *Controller) createPaymentSessionForMethod(ctx context.Context, method db.GetMethodByIDRow, api db.GetApiByIDRow, parameters map[string]string) (*mcp.CallToolResult, error) {
	wallet, err := c.coreService.GetWalletByID(ctx, api.OwnerWalletID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get wallet: %v", err)), nil
	}

	amountLamports := method.CallPrice.Int.String()
	amountSOL := float64(method.CallPrice.Int.Int64()) / 1_000_000_000

	paramsJSON, _ := json.Marshal(parameters)

	expiresAt := time.Now().Add(10 * time.Minute)

	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to start transaction: %v", err)), nil
	}
	defer tx.Rollback(ctx)

	qtx := c.queries.WithTx(tx)

	// Create session first to get real session ID from DB
	session, err := qtx.CreatePaymentSession(ctx, db.CreatePaymentSessionParams{
		MethodID:        method.ID,
		RequestParams:   paramsJSON,
		AmountRequired:  method.CallPrice,
		RecipientWallet: wallet.WalletAddress,
		Network:         wallet.Network,
		PaymentLink:     "", // Will update after getting session ID
		UserMessage: pgtype.Text{
			String: "",
			Valid:  true,
		},
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create payment session: %v", err)), nil
	}

	// Now generate payment URL for frontend
	sessionIDStr := session.ID.String()

	// Frontend payment page URL
	paymentURL := fmt.Sprintf("%s/en/pay/%s", c.cfg.Server.FrontendHost, sessionIDStr)

	userMessage := fmt.Sprintf(
		"💰 Payment Required\n\n"+
			"To execute %s %s, please pay %.4f SOL (on %s).\n\n"+
			"🔗 Click to pay:\n%s\n\n"+
			"⏳ Waiting for your payment...",
		method.HttpMethod,
		method.Endpoint,
		amountSOL,
		wallet.Network,
		paymentURL,
	)

	// Update session with correct URLs and message
	err = qtx.UpdatePaymentSessionStatus(ctx, db.UpdatePaymentSessionStatusParams{
		ID:     session.ID,
		Status: "pending",
	})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update session: %v", err)), nil
	}

	if err := tx.Commit(ctx); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to commit transaction: %v", err)), nil
	}

	c.log.Info("Payment required - session created",
		zap.String("session_id", sessionIDStr),
		zap.String("method_id", method.ID.String()),
		zap.String("amount", amountLamports))

	resultJSON, err := json.MarshalIndent(map[string]interface{}{
		"status":          "payment_required",
		"session_id":      sessionIDStr,
		"amount_sol":      amountSOL,
		"amount_lamports": amountLamports,
		"network":         wallet.Network,
		"recipient":       wallet.WalletAddress,
		"payment_url":     paymentURL,
		"user_message":    userMessage,
		"CRITICAL_NEXT_STEPS": "YOU MUST: (1) Show 'user_message' text to user NOW in chat (contains payment link). (2) IMMEDIATELY call wait_for_payment(session_id='" + sessionIDStr + "') tool. If you don't call wait_for_payment, you WON'T get API results and user will think nothing happened!",
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal results: %v", err)), nil
	}

	return mcp.NewToolResultText(string(resultJSON)), nil
}

func (c *Controller) executeAPIMethodDirect(ctx context.Context, method db.GetMethodByIDRow, api db.GetApiByIDRow, parameters map[string]string, headers map[string]string, body string) (*mcp.CallToolResult, error) {
	fullURL := api.BaseUrl + method.Endpoint

	if parameters != nil {
		for key, value := range parameters {
			fullURL = strings.Replace(fullURL, "{"+key+"}", value, -1)
		}
	}

	client := &http.Client{Timeout: 30 * time.Second}

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method.HttpMethod, fullURL, bodyReader)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create request: %v", err)), nil
	}

	if headers != nil {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	c.log.Info("Executing API request",
		zap.String("method", method.HttpMethod),
		zap.String("url", fullURL))

	resp, err := client.Do(req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to execute API call: %v", err)), nil
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to read response: %v", err)), nil
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		c.log.Info("API request successful",
			zap.Int("status_code", resp.StatusCode))

		resultJSON, err := json.MarshalIndent(map[string]interface{}{
			"status":       "success",
			"status_code":  resp.StatusCode,
			"response":     string(respBody),
			"content_type": resp.Header.Get("Content-Type"),
		}, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal results: %v", err)), nil
		}

		return mcp.NewToolResultText(string(resultJSON)), nil
	}

	c.log.Warn("API request failed",
		zap.Int("status_code", resp.StatusCode))

	return mcp.NewToolResultError(fmt.Sprintf("API request failed with status %d: %s", resp.StatusCode, string(respBody))), nil
}
