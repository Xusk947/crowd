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
	"fiber-di-server-template/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

type ExecuteAPIRequest struct {
	Parameters map[string]string `json:"parameters"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

type ExecuteAPIResponse struct {
	Status         string                 `json:"status"`
	SessionID      string                 `json:"session_id,omitempty"`
	PaymentURL     string                 `json:"payment_url,omitempty"`
	AmountSOL      float64                `json:"amount_sol,omitempty"`
	AmountLamports string                 `json:"amount_lamports,omitempty"`
	Network        string                 `json:"network,omitempty"`
	Recipient      string                 `json:"recipient,omitempty"`
	Message        string                 `json:"message,omitempty"`
	APIResponse    map[string]interface{} `json:"api_response,omitempty"`
}

// HandleExecuteAPI godoc
// @Summary      Execute API method (create payment session if paid)
// @Description  Execute an API method. If free - returns results immediately. If paid - creates payment session and returns payment_url for user to pay.
// @Tags         API Execution
// @Accept       json
// @Produce      json
// @Param        method_id path string true "API Method UUID"
// @Param        request body ExecuteAPIRequest false "API parameters and options"
// @Success      200 {object} ExecuteAPIResponse "Free API executed successfully"
// @Success      202 {object} ExecuteAPIResponse "Payment required - session created"
// @Failure      400 {object} utils.Response "Invalid request"
// @Failure      404 {object} utils.Response "Method not found"
// @Router       /discovery/execute/{method_id} [post]
func (c *Controller) HandleExecuteAPI(ctx *fiber.Ctx) error {
	methodIDStr := ctx.Params("method_id")

	var methodID pgtype.UUID
	if err := methodID.Scan(methodIDStr); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid method_id: %w", err))
	}

	var req ExecuteAPIRequest
	if err := ctx.BodyParser(&req); err != nil {
		// Allow empty body
		req = ExecuteAPIRequest{
			Parameters: make(map[string]string),
			Headers:    make(map[string]string),
		}
	}

	// Get method details
	method, err := c.queries.GetMethodByID(ctx.Context(), methodID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("method not found: %w", err))
	}

	// Get API details
	api, err := c.coreService.GetAPIByMethodID(ctx.Context(), methodID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("API not found: %w", err))
	}

	// Check if payment required
	isPaid := method.CallPrice.Int != nil && method.CallPrice.Int.Int64() > 0

	if !isPaid {
		// Free method - execute immediately
		apiResult, err := c.executeAPIMethodDirectHTTP(ctx.Context(), method, api, req.Parameters, req.Headers, req.Body)
		if err != nil {
			return utils.FromError(ctx, fiber.StatusInternalServerError, err)
		}

		return utils.FromData(ctx, fiber.StatusOK, ExecuteAPIResponse{
			Status:      "success",
			Message:     "API executed successfully",
			APIResponse: apiResult,
		})
	}

	// Paid method - create payment session
	sessionResp, err := c.createPaymentSessionHTTP(ctx.Context(), method, api, req.Parameters)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, err)
	}

	return utils.FromData(ctx, fiber.StatusAccepted, sessionResp)
}

// HandleWaitForExecution godoc
// @Summary      Wait for payment and get API results
// @Description  Long-polling endpoint that waits for payment confirmation and returns API execution results. Timeout after 5 minutes.
// @Tags         API Execution
// @Produce      json
// @Param        session_id path string true "Payment session UUID"
// @Success      200 {object} ExecuteAPIResponse "Payment confirmed and API executed"
// @Failure      400 {object} utils.Response "Invalid session_id"
// @Failure      404 {object} utils.Response "Session not found"
// @Failure      408 {object} utils.Response "Timeout waiting for payment"
// @Router       /discovery/execute/wait/{session_id} [get]
func (c *Controller) HandleWaitForExecution(ctx *fiber.Ctx) error {
	sessionIDStr := ctx.Params("session_id")

	var sessionID pgtype.UUID
	if err := sessionID.Scan(sessionIDStr); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid session_id: %w", err))
	}

	timeout := 5 * time.Minute
	checkInterval := 2 * time.Second
	deadline := time.Now().Add(timeout)

	c.log.Info("Waiting for payment",
		zap.String("session_id", sessionIDStr),
		zap.Duration("timeout", timeout))

	for time.Now().Before(deadline) {
		session, err := c.queries.GetPaymentSessionByID(ctx.Context(), sessionID)
		if err != nil {
			return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("session not found: %w", err))
		}

		if session.Status == "completed" {
			// Payment completed - execute API
			c.log.Info("Payment confirmed, executing API",
				zap.String("session_id", sessionIDStr))

			result, err := c.executeAPIFromSession(ctx.Context(), session)
			if err != nil {
				return utils.FromError(ctx, fiber.StatusInternalServerError, err)
			}

			return utils.FromData(ctx, fiber.StatusOK, ExecuteAPIResponse{
				Status:      "success",
				Message:     "Payment confirmed and API executed",
				SessionID:   sessionIDStr,
				APIResponse: result,
			})
		}

		if session.Status == "expired" || session.Status == "cancelled" {
			return utils.FromError(ctx, fiber.StatusGone, fmt.Errorf("session %s", session.Status))
		}

		time.Sleep(checkInterval)
	}

	return utils.FromError(ctx, fiber.StatusRequestTimeout, fmt.Errorf("timeout waiting for payment"))
}

func (c *Controller) createPaymentSessionHTTP(ctx context.Context, method db.GetMethodByIDRow, api db.GetApiByIDRow, parameters map[string]string) (*ExecuteAPIResponse, error) {
	wallet, err := c.coreService.GetWalletByID(ctx, api.OwnerWalletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	amountLamports := method.CallPrice.Int.String()
	amountSOL := float64(method.CallPrice.Int.Int64()) / 1_000_000_000

	paramsJSON, _ := json.Marshal(parameters)
	expiresAt := time.Now().Add(10 * time.Minute)

	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := c.queries.WithTx(tx)

	session, err := qtx.CreatePaymentSession(ctx, db.CreatePaymentSessionParams{
		MethodID:        method.ID,
		RequestParams:   paramsJSON,
		AmountRequired:  method.CallPrice,
		RecipientWallet: wallet.WalletAddress,
		Network:         wallet.Network,
		PaymentLink:     "",
		UserMessage: pgtype.Text{
			String: "",
			Valid:  true,
		},
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create payment session: %w", err)
	}

	sessionIDStr := session.ID.String()
	paymentURL := fmt.Sprintf("%s/en/pay/%s", c.cfg.Server.FrontendHost, sessionIDStr)

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	c.log.Info("Payment session created via HTTP",
		zap.String("session_id", sessionIDStr),
		zap.String("method_id", method.ID.String()))

	return &ExecuteAPIResponse{
		Status:         "payment_required",
		SessionID:      sessionIDStr,
		PaymentURL:     paymentURL,
		AmountSOL:      amountSOL,
		AmountLamports: amountLamports,
		Network:        wallet.Network,
		Recipient:      wallet.WalletAddress,
		Message:        fmt.Sprintf("Please pay %.4f SOL to execute %s %s", amountSOL, method.HttpMethod, method.Endpoint),
	}, nil
}

func (c *Controller) executeAPIMethodDirectHTTP(ctx context.Context, method db.GetMethodByIDRow, api db.GetApiByIDRow, parameters map[string]string, headers map[string]string, body string) (map[string]interface{}, error) {
	fullURL := api.BaseUrl + method.Endpoint

	// Replace path parameters
	for key, value := range parameters {
		fullURL = strings.ReplaceAll(fullURL, "{"+key+"}", value)
		fullURL = strings.ReplaceAll(fullURL, ":"+key, value)
	}

	// Create HTTP request
	var reqBody io.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method.HttpMethod, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Execute request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute API: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		result = map[string]interface{}{
			"raw_response": string(bodyBytes),
		}
	}

	result["status_code"] = resp.StatusCode

	return result, nil
}

func (c *Controller) executeAPIFromSession(ctx context.Context, session db.CorePaymentSession) (map[string]interface{}, error) {
	// Get method and API details
	method, err := c.queries.GetMethodByID(ctx, session.MethodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get method: %w", err)
	}

	api, err := c.coreService.GetAPIByMethodID(ctx, session.MethodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get API: %w", err)
	}

	// Parse parameters
	var parameters map[string]string
	if len(session.RequestParams) > 0 {
		if err := json.Unmarshal(session.RequestParams, &parameters); err != nil {
			return nil, fmt.Errorf("failed to parse parameters: %w", err)
		}
	}

	// Execute API
	return c.executeAPIMethodDirectHTTP(ctx, method, api, parameters, nil, "")
}
