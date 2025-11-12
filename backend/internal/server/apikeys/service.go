package apikeys

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	db "fiber-di-server-template/db/gen/queries.go"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pkg/errors"
)

type IService interface {
	CreateAPIKey(ctx context.Context, walletID pgtype.UUID, req CreateAPIKeyRequest) (*APIKeyResponse, error)
	GetAPIKeys(ctx context.Context, walletID pgtype.UUID) ([]APIKeyResponse, error)
	DeleteAPIKey(ctx context.Context, walletID, tokenID pgtype.UUID) error
	GetAPIKeyLogs(ctx context.Context, tokenID pgtype.UUID, limit, offset int32) ([]APIKeyLogResponse, error)
}

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) IService {
	return &Service{repo: repo}
}

func (s *Service) CreateAPIKey(ctx context.Context, walletID pgtype.UUID, req CreateAPIKeyRequest) (*APIKeyResponse, error) {
	token, err := generateSecureToken(32)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate token")
	}

	var expiresAt pgtype.Timestamptz
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return nil, errors.Wrap(err, "invalid expires_at format")
		}
		expiresAt = pgtype.Timestamptz{Time: t, Valid: true}
	}

	apiToken, err := s.repo.CreateAPIToken(ctx, db.CreateApiTokenParams{
		WalletID:  walletID,
		Token:     token,
		Name:      req.Name,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create API token")
	}

	return &APIKeyResponse{
		ID:        apiToken.ID,
		Name:      apiToken.Name,
		Token:     apiToken.Token,
		LastUsed:  timePtr(apiToken.LastUsed),
		IsActive:  apiToken.IsActive.Bool,
		CreatedAt: apiToken.CreatedAt.Time,
		ExpiresAt: timePtr(apiToken.ExpiresAt),
	}, nil
}

func (s *Service) GetAPIKeys(ctx context.Context, walletID pgtype.UUID) ([]APIKeyResponse, error) {
	tokens, err := s.repo.GetAPITokensByWalletID(ctx, walletID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get API tokens")
	}

	var result []APIKeyResponse
	for _, t := range tokens {
		result = append(result, APIKeyResponse{
			ID:        t.ID,
			Name:      t.Name,
			LastUsed:  timePtr(t.LastUsed),
			IsActive:  t.IsActive.Bool,
			CreatedAt: t.CreatedAt.Time,
			ExpiresAt: timePtr(t.ExpiresAt),
		})
	}

	return result, nil
}

func (s *Service) DeleteAPIKey(ctx context.Context, walletID, tokenID pgtype.UUID) error {
	return s.repo.DeleteAPIToken(ctx, tokenID, walletID)
}

func (s *Service) GetAPIKeyLogs(ctx context.Context, tokenID pgtype.UUID, limit, offset int32) ([]APIKeyLogResponse, error) {
	logs, err := s.repo.GetAPITokenLogsByTokenID(ctx, tokenID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get API token logs")
	}

	var result []APIKeyLogResponse
	for _, l := range logs {
		result = append(result, APIKeyLogResponse{
			ID:             l.ID,
			Endpoint:       textPtr(l.Endpoint),
			RequestMethod:  textPtr(l.RequestMethod),
			StatusCode:     int32Ptr(l.StatusCode),
			ResponseTimeMs: int32Ptr(l.ResponseTimeMs),
			CreatedAt:      l.CreatedAt.Time,
		})
	}

	return result, nil
}

func generateSecureToken(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("sk_%s", base64.URLEncoding.EncodeToString(b)), nil
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if t.Valid {
		return &t.Time
	}
	return nil
}

func textPtr(t pgtype.Text) *string {
	if t.Valid {
		return &t.String
	}
	return nil
}

func int32Ptr(i pgtype.Int4) *int32 {
	if i.Valid {
		return &i.Int32
	}
	return nil
}
