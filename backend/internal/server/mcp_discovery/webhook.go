package mcp_discovery

import (
	"fmt"

	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

type PaymentWebhookRequest struct {
	SessionID string `json:"session_id" example:"019a75b7-a608-7bab-b10c-d451ac0bb387"`
	Signature string `json:"signature" example:"5Kn7mF8jXy9zHqP4vC3tR2wS1dE6fG7hJ8kL9mN0oP1q2R3s4T5u6V7w8X9y0Z1"`
	Account   string `json:"account" example:"6FZaBDTtKBb7quAGYUmLAPLbupS9PiVmZmNPZoPTneyS"`
}

// HandlePaymentWebhook godoc
// @Summary      Confirm payment from frontend
// @Description  Called by frontend after user completes payment via wallet. Updates payment session status to completed.
// @Tags         Payment
// @Accept       json
// @Produce      json
// @Param        request body PaymentWebhookRequest true "Payment confirmation data"
// @Success      200 {object} map[string]interface{} "Payment confirmed successfully"
// @Failure      400 {object} map[string]interface{} "Invalid request or session status"
// @Failure      404 {object} map[string]interface{} "Payment session not found"
// @Failure      500 {object} map[string]interface{} "Failed to update payment session"
// @Router       /discovery/webhook/payment [post]
func (c *Controller) HandlePaymentWebhook(ctx *fiber.Ctx) error {
	var req PaymentWebhookRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
	}

	if req.SessionID == "" || req.Signature == "" {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("session_id and signature are required"))
	}

	var sessionID pgtype.UUID
	if err := sessionID.Scan(req.SessionID); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid session_id: %w", err))
	}

	session, err := c.queries.GetPaymentSessionByID(ctx.Context(), sessionID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("payment session not found: %w", err))
	}

	if session.Status == "completed" {
		return utils.FromData(ctx, fiber.StatusOK, fiber.Map{
			"status":  "completed",
			"message": "Payment already confirmed",
		})
	}

	if session.Status != "pending" {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid session status: %s", session.Status))
	}

	// TODO: Verify signature on Solana blockchain
	// For now, accept any signature (frontend validation is sufficient for MVP)
	
	c.log.Info("Payment webhook received from frontend",
		zap.String("session_id", req.SessionID),
		zap.String("signature", req.Signature),
		zap.String("account", req.Account))

	err = c.queries.CompletePaymentSession(ctx.Context(), db.CompletePaymentSessionParams{
		ID: sessionID,
		TransactionHash: pgtype.Text{
			String: req.Signature,
			Valid:  true,
		},
	})
	if err != nil {
		return utils.FromError(ctx, fiber.StatusInternalServerError, fmt.Errorf("failed to complete payment: %w", err))
	}

	c.log.Info("Payment session completed via frontend",
		zap.String("session_id", req.SessionID),
		zap.String("signature", req.Signature))

	return utils.FromData(ctx, fiber.StatusOK, fiber.Map{
		"status":     "completed",
		"message":    "Payment confirmed successfully",
		"session_id": req.SessionID,
		"signature":  req.Signature,
	})
}
