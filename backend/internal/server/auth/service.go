package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/pkg/config"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

type IService interface {
	GenerateNonce() (string, string, error)
	LoginWithWallet(ctx context.Context, req LoginWithSolanaWalletRequest) (*LoginWithSolanaWalletResponse, error)
	Logout(ctx context.Context, walletID pgtype.UUID, req LogoutRequest) error
	RefreshToken(ctx context.Context, req RefreshTokenRequest) (*RefreshTokenResponse, error)
}

type Service struct {
	repo       IRepository
	config     *config.Config
	verifier   *SignatureVerifier
	nonceStore NonceStore
	log        *zap.Logger
}

func NewService(repo IRepository, cfg *config.Config, nonceStore NonceStore, log *zap.Logger) IService {
	return &Service{
		repo:       repo,
		config:     cfg,
		verifier:   NewSignatureVerifier(),
		nonceStore: nonceStore,
		log:        log.Named("auth_service"),
	}
}

func (s *Service) GenerateNonce() (string, string, error) {
	nonceBytes := make([]byte, 32)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", "", err
	}

	nonce := base64.StdEncoding.EncodeToString(nonceBytes)
	message := GenerateAuthMessage(nonce)

	ctx := context.Background()
	if err := s.nonceStore.StoreNonce(ctx, nonce); err != nil {
		return "", "", err
	}

	return nonce, message, nil
}

func (s *Service) LoginWithWallet(ctx context.Context, req LoginWithSolanaWalletRequest) (*LoginWithSolanaWalletResponse, error) {
	if req.WalletAddress == "" {
		return nil, errors.New("wallet address is required")
	}

	if req.Network == "" {
		return nil, errors.New("network is required")
	}

	if req.Network != NetworkMainnet && req.Network != NetworkDevnet && req.Network != NetworkTestnet {
		return nil, errors.New("invalid network type. Must be one of: mainnet, devnet, testnet")
	}

	if req.Signature == "" {
		return nil, errors.New("signature is required")
	}

	if req.Nonce == "" {
		return nil, errors.New("nonce is required")
	}

	if err := s.nonceStore.ValidateAndConsumeNonce(ctx, req.Nonce); err != nil {
		return nil, errors.New("nonce validation failed: " + err.Error())
	}

	message := GenerateAuthMessage(req.Nonce)
	if err := s.verifier.VerifySignature(req.WalletAddress, req.Signature, message); err != nil {
		return nil, errors.New("signature verification failed: " + err.Error())
	}

	wallet, err := s.repo.GetWallet(ctx, req.WalletAddress, string(req.Network))
	if err != nil {
		return nil, err
	}

	if wallet == nil {
		proofType := pgtype.Text{String: "ed25519", Valid: true}
		proofValue := pgtype.Text{String: req.Signature, Valid: true}

		err = s.repo.CreateWallet(ctx, db.CreateWalletParams{
			WalletAddress: req.WalletAddress,
			Network:       string(req.Network),
			ProofType:     proofType,
			ProofValue:    proofValue,
		})
		if err != nil {
			return nil, err
		}

		wallet, err = s.repo.GetWallet(ctx, req.WalletAddress, string(req.Network))
		if err != nil {
			return nil, err
		}
	}

	tokenPair, refreshTokenStr, err := GenerateTokenPair(wallet.ID, s.config.Auth.JWTSecret)
	if err != nil {
		return nil, err
	}

	expiresAt := pgtype.Timestamptz{
		Time:  time.Now().Add(7 * 24 * time.Hour),
		Valid: true,
	}

	_, err = s.repo.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		WalletID:  wallet.ID,
		Token:     refreshTokenStr,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, err
	}

	return &LoginWithSolanaWalletResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		Network:      NetworkType(wallet.Network),
	}, nil
}

func (s *Service) Logout(ctx context.Context, walletID pgtype.UUID, req LogoutRequest) error {
	if req.RefreshToken != "" {
		if err := s.repo.RevokeRefreshToken(ctx, req.RefreshToken); err != nil {
			return err
		}
	} else {
		if err := s.repo.RevokeUserRefreshTokens(ctx, walletID); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) RefreshToken(ctx context.Context, req RefreshTokenRequest) (*RefreshTokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, errors.New("refresh token is required")
	}

	s.log.Debug("Attempting to refresh token", zap.String("token_prefix", req.RefreshToken[:10]))

	oldToken, err := s.repo.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.log.Warn("Refresh token not found or expired",
			zap.String("token_prefix", req.RefreshToken[:10]),
			zap.Error(err))
		return nil, errors.New("invalid or expired refresh token")
	}

	s.log.Debug("Old refresh token found, revoking it",
		zap.String("wallet_id", oldToken.WalletID.String()))

	if err = s.repo.RevokeRefreshToken(ctx, req.RefreshToken); err != nil {
		return nil, fmt.Errorf("revoke token error: %w", err)
	}

	tokenPair, refreshTokenStr, err := GenerateTokenPair(oldToken.WalletID, s.config.Auth.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("error while creating token pair: %w", err)
	}

	expiresAt := pgtype.Timestamptz{
		Time:  time.Now().Add(7 * 24 * time.Hour),
		Valid: true,
	}

	newToken, err := s.repo.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		WalletID:  oldToken.WalletID,
		Token:     refreshTokenStr,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("creating refresh record error: %w", err)
	}

	s.log.Info("Token refreshed successfully",
		zap.String("wallet_id", oldToken.WalletID.String()),
		zap.String("new_token_prefix", newToken.Token[:10]))

	return &RefreshTokenResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}, nil
}
