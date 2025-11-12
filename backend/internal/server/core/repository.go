package core

import (
	"context"
	db "fiber-di-server-template/db/gen/queries.go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IRepository interface {
	CreateAPI(ctx context.Context, arg db.CreateApiParams) (db.CreateApiRow, error)
	GetAPIByID(ctx context.Context, id pgtype.UUID) (db.GetApiByIDRow, error)
	GetAPIsByOwnerID(ctx context.Context, ownerID pgtype.UUID) ([]db.GetApisByOwnerWalletIDRow, error)
	GetAPIs(ctx context.Context, arg db.GetApisParams) ([]db.GetApisRow, error)
	GetApisWithoutEmbeddings(ctx context.Context, limit int32) ([]db.GetApisWithoutEmbeddingsRow, error)
	UpdateAPI(ctx context.Context, arg db.UpdateApiParams) (db.UpdateApiRow, error)
	UpdateAPIEmbedding(ctx context.Context, arg db.UpdateApiEmbeddingParams) error
	DeleteAPI(ctx context.Context, id pgtype.UUID) error
	IsApiOwner(ctx context.Context, arg db.IsApiOwnerParams) (bool, error)
	SearchAPIsSemantic(ctx context.Context, arg db.SearchApisSemanticParams) ([]db.SearchApisSemanticRow, error)

	CreateAPIMethod(ctx context.Context, arg db.CreateApiMethodParams) (db.CreateApiMethodRow, error)
	GetMethodsByApiID(ctx context.Context, apiID pgtype.UUID) ([]db.GetMethodsByApiIDRow, error)
	GetMethodByID(ctx context.Context, methodID pgtype.UUID) (db.GetMethodByIDRow, error)
	DeleteMethodsByApiID(ctx context.Context, apiID pgtype.UUID) error

	CreateMethodParameter(ctx context.Context, arg db.CreateMethodParameterParams) (db.MethodParameter, error)
	GetParametersByMethodID(ctx context.Context, methodID pgtype.UUID) ([]db.MethodParameter, error)

	CreateMethodResponse(ctx context.Context, arg db.CreateMethodResponseParams) (db.CoreApiMethodResponse, error)
	GetResponsesByMethodID(ctx context.Context, methodID pgtype.UUID) ([]db.CoreApiMethodResponse, error)

	GetWalletByID(ctx context.Context, walletID pgtype.UUID) (db.GetWalletByIDRow, error)

	BeginTx(ctx context.Context) (pgx.Tx, error)
	WithTx(tx pgx.Tx) *db.Queries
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

func (r *Repository) CreateAPI(ctx context.Context, arg db.CreateApiParams) (db.CreateApiRow, error) {
	return r.queries.CreateApi(ctx, arg)
}

func (r *Repository) GetAPIByID(ctx context.Context, id pgtype.UUID) (db.GetApiByIDRow, error) {
	return r.queries.GetApiByID(ctx, id)
}

func (r *Repository) GetAPIsByOwnerID(ctx context.Context, ownerID pgtype.UUID) ([]db.GetApisByOwnerWalletIDRow, error) {
	return r.queries.GetApisByOwnerWalletID(ctx, ownerID)
}

func (r *Repository) UpdateAPI(ctx context.Context, arg db.UpdateApiParams) (db.UpdateApiRow, error) {
	return r.queries.UpdateApi(ctx, arg)
}

func (r *Repository) DeleteAPI(ctx context.Context, id pgtype.UUID) error {
	return r.queries.DeleteApi(ctx, id)
}

func (r *Repository) IsApiOwner(ctx context.Context, arg db.IsApiOwnerParams) (bool, error) {
	return r.queries.IsApiOwner(ctx, arg)
}

func (r *Repository) GetAPIs(ctx context.Context, arg db.GetApisParams) ([]db.GetApisRow, error) {
	return r.queries.GetApis(ctx, arg)
}

func (r *Repository) CreateAPIMethod(ctx context.Context, arg db.CreateApiMethodParams) (db.CreateApiMethodRow, error) {
	return r.queries.CreateApiMethod(ctx, arg)
}

func (r *Repository) GetMethodsByApiID(ctx context.Context, apiID pgtype.UUID) ([]db.GetMethodsByApiIDRow, error) {
	return r.queries.GetMethodsByApiID(ctx, apiID)
}

func (r *Repository) DeleteMethodsByApiID(ctx context.Context, apiID pgtype.UUID) error {
	return r.queries.DeleteMethodsByApiID(ctx, apiID)
}

func (r *Repository) CreateMethodParameter(ctx context.Context, arg db.CreateMethodParameterParams) (db.MethodParameter, error) {
	return r.queries.CreateMethodParameter(ctx, arg)
}

func (r *Repository) GetParametersByMethodID(ctx context.Context, methodID pgtype.UUID) ([]db.MethodParameter, error) {
	return r.queries.GetParametersByMethodID(ctx, methodID)
}

func (r *Repository) CreateMethodResponse(ctx context.Context, arg db.CreateMethodResponseParams) (db.CoreApiMethodResponse, error) {
	return r.queries.CreateMethodResponse(ctx, arg)
}

func (r *Repository) GetResponsesByMethodID(ctx context.Context, methodID pgtype.UUID) ([]db.CoreApiMethodResponse, error) {
	return r.queries.GetResponsesByMethodID(ctx, methodID)
}

func (r *Repository) GetWalletByID(ctx context.Context, walletID pgtype.UUID) (db.GetWalletByIDRow, error) {
	return r.queries.GetWalletByID(ctx, walletID)
}

func (r *Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *Repository) WithTx(tx pgx.Tx) *db.Queries {
	return r.queries.WithTx(tx)
}

func (r *Repository) UpdateAPIEmbedding(ctx context.Context, arg db.UpdateApiEmbeddingParams) error {
	return r.queries.UpdateApiEmbedding(ctx, arg)
}

func (r *Repository) SearchAPIsSemantic(ctx context.Context, arg db.SearchApisSemanticParams) ([]db.SearchApisSemanticRow, error) {
	return r.queries.SearchApisSemantic(ctx, arg)
}

func (r *Repository) GetApisWithoutEmbeddings(ctx context.Context, limit int32) ([]db.GetApisWithoutEmbeddingsRow, error) {
	return r.queries.GetApisWithoutEmbeddings(ctx, limit)
}

func (r *Repository) GetMethodByID(ctx context.Context, methodID pgtype.UUID) (db.GetMethodByIDRow, error) {
	return r.queries.GetMethodByID(ctx, methodID)
}
