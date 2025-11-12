package auth

import (
	"fiber-di-server-template/internal/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

type IController interface {
	GetNonce(ctx *fiber.Ctx) error
	LoginWithWallet(ctx *fiber.Ctx) error
	Logout(ctx *fiber.Ctx) error
	RefreshToken(ctx *fiber.Ctx) error
}

type Controller struct {
	Service IService
	log     *zap.Logger
}

func NewController(service IService, log *zap.Logger, api fiber.Router, jwtMiddleware JWTMiddleware) IController {
	c := &Controller{
		Service: service,
		log:     log,
	}

	route := api.Group("/auth")

	route.Get("/nonce", c.GetNonce)
	route.Post("/login/wallet", c.LoginWithWallet)
	route.Post("/refresh", c.RefreshToken)
	route.Post("/logout", jwtMiddleware, c.Logout)

	log.Info("ℹ️ Auth initialized")

	return c
}

// GetNonce godoc
// @Summary      Get authentication nonce
// @Description  Generates a random nonce for wallet signature verification. Nonce is valid for 5 minutes. Client must sign this nonce and send it with login request. Each nonce can only be used once.
// @Tags         Auth
// @Produce      json
// @Success      200  {object}  utils.Response{data=object{nonce=string,message=string}} "Nonce and message to sign. Valid for 5 minutes."
// @Failure      500  {object}  utils.Response "Internal server error"
// @Router       /auth/nonce [get]
func (c *Controller) GetNonce(ctx *fiber.Ctx) error {
	nonce, message, err := c.Service.GenerateNonce()
	if err != nil {
		return utils.FromError(ctx, 500, err)
	}

	return utils.FromData(ctx, 200, fiber.Map{
		"nonce":   nonce,
		"message": message,
	})
}

// LoginWithWallet godoc
// @Summary      Login via Solana wallet
// @Description  Authenticates user by verifying Solana wallet signature. First get nonce from /auth/nonce, sign the message with wallet, then send signature here. Nonce expires in 5 minutes and can only be used once. Network must be one of: mainnet, devnet, testnet
// @Accept       json
// @Produce      json
// @Param        body  body      auth.LoginWithSolanaWalletRequest  true  "Wallet address, network, signature (base64), and nonce"
// @Success      200   {object}  utils.Response{data=auth.LoginWithSolanaWalletResponse} "Successful login. Tokens and network will be in 'data' field"
// @Failure      400   {object}  utils.Response "Invalid request body or missing required fields"
// @Failure      401   {object}  utils.Response "Signature verification failed or nonce invalid/expired"
// @Failure      500   {object}  utils.Response "Internal server error"
// @Router       /auth/login/wallet [post]
func (c *Controller) LoginWithWallet(ctx *fiber.Ctx) error {
	c.log.Debug("Login attempt",
		zap.String("body", string(ctx.Body())),
		zap.String("content_type", string(ctx.Request().Header.ContentType())))

	var req LoginWithSolanaWalletRequest
	if err := ctx.BodyParser(&req); err != nil {
		c.log.Error("Body parser error",
			zap.Error(err),
			zap.String("body", string(ctx.Body())))
		return utils.FromError(ctx, 400, err)
	}

	c.log.Debug("Parsed request",
		zap.String("wallet", req.WalletAddress),
		zap.String("network", string(req.Network)),
		zap.String("nonce", req.Nonce),
		zap.Int("signature_len", len(req.Signature)))

	if req.WalletAddress == "" || req.Network == "" || req.Signature == "" || req.Nonce == "" {
		return utils.FromError(ctx, 400, fiber.NewError(400, "missing required fields: wallet_address, network, signature, nonce"))
	}

	resp, err := c.Service.LoginWithWallet(ctx.Context(), req)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "signature verification failed") ||
			strings.Contains(errMsg, "nonce validation failed") {
			return utils.FromError(ctx, 401, err)
		}
		return utils.FromError(ctx, 500, err)
	}

	return utils.FromData(ctx, 200, resp)
}

// Logout godoc
// @Summary      Logout user
// @Description  Revokes refresh token(s) for the authenticated user. If refresh_token is provided in body, only that token is revoked. Otherwise, all user's refresh tokens are revoked. Requires valid JWT access token in Authorization header.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      auth.LogoutRequest  false  "Optional refresh token to revoke. If not provided, all tokens are revoked."
// @Success      200   {object}  utils.Response{data=object{message=string}} "Successfully logged out"
// @Failure      400   {object}  utils.Response "Invalid request body"
// @Failure      401   {object}  utils.Response "Unauthorized - invalid or missing token"
// @Failure      500   {object}  utils.Response "Internal server error"
// @Router       /auth/logout [post]
func (c *Controller) Logout(ctx *fiber.Ctx) error {
	walletID, ok := ctx.Locals("wallet_id").(pgtype.UUID)
	if !ok {
		return utils.FromError(ctx, 401, fiber.NewError(401, "unauthorized"))
	}

	var req LogoutRequest
	if err := ctx.BodyParser(&req); err != nil {
		req = LogoutRequest{}
	}

	if err := c.Service.Logout(ctx.Context(), walletID, req); err != nil {
		return utils.FromError(ctx, 500, err)
	}

	return utils.FromData(ctx, 200, fiber.Map{
		"message": "successfully logged out",
	})
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Rotates refresh token and generates new access and refresh tokens. Old refresh token is revoked after successful rotation. Refresh tokens are valid for 7 days.
// @Accept       json
// @Produce      json
// @Param        body  body      auth.RefreshTokenRequest  true  "Refresh token to rotate"
// @Success      200   {object}  utils.Response{data=auth.RefreshTokenResponse} "New token pair. Old refresh token is revoked."
// @Failure      400   {object}  utils.Response "Invalid request body or missing refresh token"
// @Failure      401   {object}  utils.Response "Invalid or expired refresh token"
// @Failure      500   {object}  utils.Response "Internal server error"
// @Router       /auth/refresh [post]
func (c *Controller) RefreshToken(ctx *fiber.Ctx) error {
	var req RefreshTokenRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.FromError(ctx, 400, err)
	}

	resp, err := c.Service.RefreshToken(ctx.Context(), req)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "invalid or expired") {
			return utils.FromError(ctx, 401, err)
		}
		return utils.FromError(ctx, 500, err)
	}

	return utils.FromData(ctx, 200, resp)
}
