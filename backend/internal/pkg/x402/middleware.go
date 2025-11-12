package x402

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Config struct {
	Network           string
	Asset             string
	PayTo             string
	FacilitatorURL    string
	MaxTimeoutSeconds int
	Enabled           bool
}

type Middleware struct {
	config      Config
	Facilitator *FacilitatorClient
	log         *zap.Logger
}

func NewMiddleware(config Config, log *zap.Logger) *Middleware {
	return &Middleware{
		config:      config,
		Facilitator: NewFacilitatorClient(config.FacilitatorURL),
		log:         log,
	}
}

type PaymentConfig struct {
	Amount      string
	Description string
	Resource    string
}

func (m *Middleware) RequirePayment(paymentConfig PaymentConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !m.config.Enabled {
			return c.Next()
		}

		if paymentConfig.Amount == "0" || paymentConfig.Amount == "" {
			return c.Next()
		}

		paymentHeader := c.Get(HeaderName)

		if paymentHeader == "" {
			return m.sendPaymentRequired(c, paymentConfig)
		}

		proof, err := ParsePaymentProof(paymentHeader)
		if err != nil {
			m.log.Error("Failed to parse payment proof", zap.Error(err))
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid X-PAYMENT header format",
			})
		}

		if proof.X402Version != Version {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("Unsupported x402 version: %d", proof.X402Version),
			})
		}

		if proof.Network != m.config.Network {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("Unsupported network: %s", proof.Network),
			})
		}

		ctx := context.Background()

		verifyResp, err := m.Facilitator.Verify(ctx, proof, paymentConfig.Resource)
		if err != nil {
			m.log.Error("Facilitator verify failed", zap.Error(err))
			return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
				"error": "Payment verification failed",
			})
		}

		if !verifyResp.Valid {
			m.log.Warn("Payment verification failed", zap.String("error", verifyResp.Error))
			return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
				"error": "Payment verification failed: " + verifyResp.Error,
			})
		}

		go func() {
			settleCtx := context.Background()
			settleResp, err := m.Facilitator.Settle(settleCtx, proof, paymentConfig.Resource)
			if err != nil {
				m.log.Error("Facilitator settle failed", zap.Error(err))
				return
			}

			if settleResp.Status == "completed" {
				m.log.Info("Payment settled successfully",
					zap.String("transaction_hash", settleResp.TransactionHash),
					zap.String("resource", paymentConfig.Resource))
			} else {
				m.log.Warn("Payment settlement failed",
					zap.String("status", settleResp.Status),
					zap.String("error", settleResp.Error))
			}
		}()

		m.log.Info("Payment verified successfully, proceeding with request",
			zap.String("network", proof.Network),
			zap.String("resource", paymentConfig.Resource))

		return c.Next()
	}
}

func (m *Middleware) sendPaymentRequired(c *fiber.Ctx, paymentConfig PaymentConfig) error {
	requirements := NewPaymentRequirements(
		m.config.Network,
		paymentConfig.Amount,
		m.config.Asset,
		m.config.PayTo,
		paymentConfig.Resource,
		paymentConfig.Description,
		m.config.MaxTimeoutSeconds,
	)

	m.log.Info("Sending payment required response",
		zap.String("resource", paymentConfig.Resource),
		zap.String("amount", paymentConfig.Amount),
		zap.String("network", m.config.Network))

	return c.Status(StatusCode).JSON(requirements)
}
