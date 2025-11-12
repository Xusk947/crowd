package apikeys

import (
	"context"
	db "fiber-di-server-template/db/gen/queries.go"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IRepository interface {
	CreateAPIToken(ctx context.Context, params db.CreateApiTokenParams) (*db.SolanaApiToken, error)
	GetAPITokensByWalletID(ctx context.Context, walletID pgtype.UUID) ([]db.SolanaApiToken, error)
	DeleteAPIToken(ctx context.Context, tokenID, walletID pgtype.UUID) error
	DeactivateAPIToken(ctx context.Context, tokenID pgtype.UUID) error
	CreateAPITokenLog(ctx context.Context, params db.CreateApiTokenLogParams) (*db.CreateApiTokenLogRow, error)
	GetAPITokenLogsByTokenID(ctx context.Context, tokenID pgtype.UUID, limit, offset int32) ([]db.CoreApiTokenLog, error)
}

type Repository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewRepository(queries *db.Queries, pool *pgxpool.Pool) IRepository {
	return &Repository{
		queries: queries,
		pool:    pool,
	}
}

func (r *Repository) CreateAPIToken(ctx context.Context, params db.CreateApiTokenParams) (*db.SolanaApiToken, error) {
	token, err := r.queries.CreateApiToken(ctx, params)
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *Repository) GetAPITokensByWalletID(ctx context.Context, walletID pgtype.UUID) ([]db.SolanaApiToken, error) {
	return r.queries.GetApiTokensByWalletID(ctx, walletID)
}

func (r *Repository) DeleteAPIToken(ctx context.Context, tokenID, walletID pgtype.UUID) error {
	return r.queries.DeleteApiToken(ctx, db.DeleteApiTokenParams{
		ID:       tokenID,
		WalletID: walletID,
	})
}

func (r *Repository) DeactivateAPIToken(ctx context.Context, tokenID pgtype.UUID) error {
	return r.queries.DeactivateApiToken(ctx, tokenID)
}

func (r *Repository) CreateAPITokenLog(ctx context.Context, params db.CreateApiTokenLogParams) (*db.CreateApiTokenLogRow, error) {
	log, err := r.queries.CreateApiTokenLog(ctx, params)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *Repository) GetAPITokenLogsByTokenID(ctx context.Context, tokenID pgtype.UUID, limit, offset int32) ([]db.CoreApiTokenLog, error) {
	return r.queries.GetApiTokenLogsByTokenID(ctx, db.GetApiTokenLogsByTokenIDParams{
		TokenID: tokenID,
		Limit:   limit,
		Offset:  offset,
	})
}
