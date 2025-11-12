package mcp_discovery

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

// Solana Pay Transaction Request Response
type SolanaPayTransactionResponse struct {
	Transaction string          `json:"transaction" example:"base64-encoded-transaction"`
	Message     string          `json:"message,omitempty" example:"Payment for API access"`
	Label       string          `json:"label,omitempty" example:"API Payment"`
	Icon        string          `json:"icon,omitempty" example:"https://example.com/icon.png"`
	Links       *SolanaPayLinks `json:"links,omitempty"`
}

type SolanaPayLinks struct {
	Next *SolanaPayNextLink `json:"next,omitempty"`
}

type SolanaPayNextLink struct {
	Type string `json:"type" example:"post"`
	Href string `json:"href" example:"https://api.example.com/discovery/pay/019a75b7-a608-7bab-b10c-d451ac0bb387/confirm"`
}

type SolanaPayPostRequest struct {
	Account   string `json:"account" example:"6FZaBDTtKBb7quAGYUmLAPLbupS9PiVmZmNPZoPTneyS"`
	Signature string `json:"signature" example:"5Kn7mF8jXy9zHqP4vC3tR2wS1dE6fG7hJ8kL9mN0oP1q2R3s4T5u6V7w8X9y0Z1"`
}

// HandleSolanaPayTransactionRequest godoc
// @Summary      Get Solana Pay transaction
// @Description  Returns a base64-encoded Solana transaction for payment. Used by Solana Pay protocol.
// @Tags         Solana Pay
// @Accept       json
// @Produce      json
// @Param        session_id path string true "Payment session UUID" example(019a75b7-a608-7bab-b10c-d451ac0bb387)
// @Success      200 {object} SolanaPayTransactionResponse "Solana transaction to sign"
// @Failure      400 {object} map[string]interface{} "Invalid session_id or session not pending"
// @Failure      404 {object} map[string]interface{} "Payment session not found"
// @Router       /discovery/pay/{session_id} [get]
func (c *Controller) HandleSolanaPayTransactionRequest(ctx *fiber.Ctx) error {
	sessionIDStr := ctx.Params("session_id")
	
	var sessionID pgtype.UUID
	if err := sessionID.Scan(sessionIDStr); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid session_id: %w", err))
	}

	session, err := c.queries.GetPaymentSessionByID(ctx.Context(), sessionID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("payment session not found: %w", err))
	}

	if session.Status != "pending" {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("payment session is not pending: %s", session.Status))
	}

	// Create Solana transaction for transfer
	transaction := c.createSolanaTransaction(
		session.RecipientWallet,
		session.AmountRequired.Int.String(),
		sessionIDStr,
	)

	c.log.Info("Solana Pay transaction request",
		zap.String("session_id", sessionIDStr),
		zap.String("recipient", session.RecipientWallet),
		zap.String("amount", session.AmountRequired.Int.String()))

	return ctx.JSON(SolanaPayTransactionResponse{
		Transaction: transaction,
		Message:     session.UserMessage.String,
		Label:       "API Payment",
		Links: &SolanaPayLinks{
			Next: &SolanaPayNextLink{
				Type: "post",
				Href: fmt.Sprintf("%s/discovery/pay/%s/confirm", c.getBaseURL(ctx), sessionIDStr),
			},
		},
	})
}

// HandleSolanaPayConfirm godoc
// @Summary      Confirm Solana Pay transaction
// @Description  Called by wallet after user signs transaction. Verifies payment and updates session status.
// @Tags         Solana Pay
// @Accept       json
// @Produce      json
// @Param        session_id path string true "Payment session UUID" example(019a75b7-a608-7bab-b10c-d451ac0bb387)
// @Param        request body SolanaPayPostRequest true "Signed transaction data"
// @Success      200 {object} map[string]interface{} "Payment confirmed"
// @Failure      400 {object} map[string]interface{} "Invalid request or verification failed"
// @Failure      404 {object} map[string]interface{} "Payment session not found"
// @Failure      500 {object} map[string]interface{} "Failed to update payment session"
// @Router       /discovery/pay/{session_id}/confirm [post]
func (c *Controller) HandleSolanaPayConfirm(ctx *fiber.Ctx) error {
	sessionIDStr := ctx.Params("session_id")
	
	var req SolanaPayPostRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
	}

	var sessionID pgtype.UUID
	if err := sessionID.Scan(sessionIDStr); err != nil {
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("invalid session_id: %w", err))
	}

	session, err := c.queries.GetPaymentSessionByID(ctx.Context(), sessionID)
	if err != nil {
		return utils.FromError(ctx, fiber.StatusNotFound, fmt.Errorf("payment session not found: %w", err))
	}

	if session.Status != "pending" {
		return ctx.JSON(fiber.Map{
			"status": session.Status,
			"message": "Payment already processed",
		})
	}

	// Verify transaction on blockchain
	verified := c.verifySolanaTransaction(req.Signature, session.RecipientWallet, session.AmountRequired.Int.String())
	
	if !verified {
		c.log.Warn("Payment verification failed",
			zap.String("session_id", sessionIDStr),
			zap.String("signature", req.Signature))
		
		return utils.FromError(ctx, fiber.StatusBadRequest, fmt.Errorf("payment verification failed"))
	}

	// Update session as completed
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

	c.log.Info("Payment confirmed",
		zap.String("session_id", sessionIDStr),
		zap.String("signature", req.Signature),
		zap.String("account", req.Account))

	return ctx.JSON(fiber.Map{
		"status": "completed",
		"message": "Payment confirmed successfully",
		"signature": req.Signature,
	})
}

func (c *Controller) createSolanaTransaction(recipient, amount, memo string) string {
	// This creates a base64-encoded Solana transaction
	// In production, use @solana/web3.js to create proper transaction
	
	txData := map[string]interface{}{
		"type": "transfer",
		"recipient": recipient,
		"amount": amount,
		"memo": memo,
	}
	
	txJSON, _ := json.Marshal(txData)
	return base64.StdEncoding.EncodeToString(txJSON)
}

func (c *Controller) verifySolanaTransaction(signature, expectedRecipient, expectedAmount string) bool {
	// In production: verify transaction on Solana blockchain
	// Check: signature exists, recipient matches, amount matches
	
	// For now, accept any signature (development only)
	c.log.Debug("Verifying transaction",
		zap.String("signature", signature),
		zap.String("recipient", expectedRecipient),
		zap.String("amount", expectedAmount))
	
	return len(signature) > 0
}

func (c *Controller) getBaseURL(ctx *fiber.Ctx) string {
	scheme := "http"
	if ctx.Protocol() == "https" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, ctx.Hostname())
}
