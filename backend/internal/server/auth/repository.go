package auth

import (
	"context"
	db "fiber-di-server-template/db/gen/queries.go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IRepository interface {
	GetWallet(ctx context.Context, walletAddress string, network string) (*db.SolanaWallet, error)
	CreateWallet(ctx context.Context, params db.CreateWalletParams) error
	CreateRefreshToken(ctx context.Context, params db.CreateRefreshTokenParams) (*db.SolanaRefreshToken, error)
	GetRefreshToken(ctx context.Context, token string) (*db.SolanaRefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
	RevokeUserRefreshTokens(ctx context.Context, walletID pgtype.UUID) error
}

type Repository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewRepository(queries *db.Queries, pool *pgxpool.Pool) IRepository {
	r := &Repository{
		queries: queries,
		pool:    pool,
	}

	return r
}

func (r *Repository) GetWallet(ctx context.Context, walletAddress string, network string) (*db.SolanaWallet, error) {
	wallet, err := r.queries.GetWallet(ctx, db.GetWalletParams{
		WalletAddress: walletAddress,
		Network:       network,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *Repository) CreateWallet(ctx context.Context, params db.CreateWalletParams) error {
	return r.queries.CreateWallet(ctx, params)
}

func (r *Repository) CreateRefreshToken(ctx context.Context, params db.CreateRefreshTokenParams) (*db.SolanaRefreshToken, error) {
	token, err := r.queries.CreateRefreshToken(ctx, params)
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *Repository) GetRefreshToken(ctx context.Context, token string) (*db.SolanaRefreshToken, error) {
	refreshToken, err := r.queries.GetRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, token string) error {
	return r.queries.RevokeRefreshToken(ctx, token)
}

func (r *Repository) RevokeUserRefreshTokens(ctx context.Context, walletID pgtype.UUID) error {
	return r.queries.RevokeUserRefreshTokens(ctx, walletID)
}
