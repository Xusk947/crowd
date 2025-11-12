package core

import (
	"context"
	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/pkg/openai"
	"fiber-di-server-template/internal/utils"
	"fmt"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"strings"
)

type IService interface {
	CreateAPI(ctx context.Context, ownerID pgtype.UUID, req CreateAPIRequest) (db.CreateApiRow, error)
	GetAPI(ctx context.Context, apiID pgtype.UUID) (db.GetApiByIDRow, error)
	GetAPIDetail(ctx context.Context, apiID pgtype.UUID) (*APIDetail, error)
	GetMyAPIs(ctx context.Context, ownerID pgtype.UUID) ([]db.GetApisByOwnerWalletIDRow, error)
	GetAPIs(ctx context.Context, limit, offset int32) ([]db.GetApisRow, error)
	UpdateAPI(ctx context.Context, ownerID pgtype.UUID, apiID pgtype.UUID, req UpdateAPIRequest) (db.UpdateApiRow, error)
	DeleteAPI(ctx context.Context, ownerID pgtype.UUID, apiID pgtype.UUID) error
	CheckAPIOwnership(ctx context.Context, ownerID pgtype.UUID, apiID pgtype.UUID) (bool, error)
	SearchAPIs(ctx context.Context, query string, limit int32) ([]db.SearchApisSemanticRow, error)
	PopulateEmbeddings(ctx context.Context) error
	GetMethodByID(ctx context.Context, methodID pgtype.UUID) (db.GetMethodByIDRow, error)
	GetAPIByMethodID(ctx context.Context, methodID pgtype.UUID) (db.GetApiByIDRow, error)
	GetWalletByID(ctx context.Context, walletID pgtype.UUID) (db.GetWalletByIDRow, error)
}

type Service struct {
	Repo   IRepository
	openAI openai.IClient
	log    *zap.Logger
}

func NewService(repo IRepository, openAI openai.IClient, log *zap.Logger) IService {
	return &Service{
		Repo:   repo,
		openAI: openAI,
		log:    log.Named("core-service"),
	}
}

func (s *Service) CreateAPI(ctx context.Context, ownerID pgtype.UUID, req CreateAPIRequest) (db.CreateApiRow, error) {
	tx, err := s.Repo.BeginTx(ctx)
	if err != nil {
		return db.CreateApiRow{}, errors.Wrap(err, "failed to begin transaction")
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	txQueries := s.Repo.WithTx(tx)

	authType := pgtype.Text{String: req.AuthType, Valid: req.AuthType != ""}
	if req.AuthType == "" {
		authType = pgtype.Text{String: "none", Valid: true}
	}
	authHeaderName := pgtype.Text{String: req.AuthHeaderName, Valid: req.AuthHeaderName != ""}
	if req.AuthHeaderName == "" {
		authHeaderName = pgtype.Text{String: "Authorization", Valid: true}
	}
	authValue := pgtype.Text{String: req.AuthValue, Valid: req.AuthValue != ""}
	docURL := pgtype.Text{String: req.DocumentationUrl, Valid: req.DocumentationUrl != ""}

	params := db.CreateApiParams{
		OwnerWalletID:    ownerID,
		Name:             req.Name,
		Description:      req.Description,
		BaseUrl:          req.BaseUrl,
		DocumentationUrl: docURL,
		AuthType:         authType,
		AuthHeaderName:   authHeaderName,
		AuthValue:        authValue,
		Tags:             req.Tags,
	}

	api, err := txQueries.CreateApi(ctx, params)
	if err != nil {
		return db.CreateApiRow{}, errors.Wrap(err, "failed to create api")
	}

	for _, method := range req.Methods {
		callPrice := pgtype.Numeric{}
		if err := callPrice.Scan(method.CallPrice); err != nil {
			return db.CreateApiRow{}, errors.Wrapf(err, "invalid call_price: %s", method.CallPrice)
		}

		methodParams := db.CreateApiMethodParams{
			ApiID:       api.ID,
			HttpMethod:  method.Method,
			Endpoint:    method.Endpoint,
			Summary:     pgtype.Text{String: method.Summary, Valid: method.Summary != ""},
			Description: pgtype.Text{String: method.Description, Valid: method.Description != ""},
			CallPrice:   callPrice,
			Tags:        method.Tags,
		}

		createdMethod, err := txQueries.CreateApiMethod(ctx, methodParams)
		if err != nil {
			return db.CreateApiRow{}, errors.Wrapf(err, "failed to create method %s %s", method.Method, method.Endpoint)
		}

		for i, param := range method.Parameters {
			paramParams := db.CreateMethodParameterParams{
				MethodID:      createdMethod.ID,
				Name:          param.Name,
				ParameterType: param.Type,
				ParameterIn:   param.In,
				Required:      pgtype.Bool{Bool: param.Required, Valid: true},
				Description:   pgtype.Text{String: param.Description, Valid: param.Description != ""},
				DefaultValue:  pgtype.Text{String: param.DefaultValue, Valid: param.DefaultValue != ""},
				DisplayOrder:  pgtype.Int4{Int32: int32(i), Valid: true},
			}

			_, err := txQueries.CreateMethodParameter(ctx, paramParams)
			if err != nil {
				return db.CreateApiRow{}, errors.Wrapf(err, "failed to create parameter %s", param.Name)
			}
		}

		for statusCode, response := range method.Responses {
			responseParams := db.CreateMethodResponseParams{
				MethodID:    createdMethod.ID,
				StatusCode:  statusCode,
				Description: pgtype.Text{String: response.Description, Valid: response.Description != ""},
			}

			_, err := txQueries.CreateMethodResponse(ctx, responseParams)
			if err != nil {
				return db.CreateApiRow{}, errors.Wrapf(err, "failed to create response %s", statusCode)
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return db.CreateApiRow{}, errors.Wrap(err, "failed to commit transaction")
	}

	go s.generateAndSaveEmbedding(context.Background(), api.ID, api.Name, api.Description, api.Tags)

	return api, nil
}

func (s *Service) GetAPI(ctx context.Context, apiID pgtype.UUID) (db.GetApiByIDRow, error) {
	return s.Repo.GetAPIByID(ctx, apiID)
}

func (s *Service) GetAPIDetail(ctx context.Context, apiID pgtype.UUID) (*APIDetail, error) {
	api, err := s.Repo.GetAPIByID(ctx, apiID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get api")
	}

	wallet, err := s.Repo.GetWalletByID(ctx, api.OwnerWalletID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get wallet")
	}

	methods, err := s.Repo.GetMethodsByApiID(ctx, apiID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get methods")
	}

	var apiMethods []APIMethodDetail
	for _, method := range methods {
		parameters, err := s.Repo.GetParametersByMethodID(ctx, method.ID)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get parameters for method %s", method.ID.Bytes)
		}

		responses, err := s.Repo.GetResponsesByMethodID(ctx, method.ID)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get responses for method %s", method.ID.Bytes)
		}

		apiMethods = append(apiMethods, APIMethodDetail{
			Method:     method,
			Parameters: parameters,
			Responses:  responses,
		})
	}

	return &APIDetail{
		API:     api,
		Methods: apiMethods,
		Wallet:  &wallet,
	}, nil
}

func (s *Service) GetMyAPIs(ctx context.Context, ownerID pgtype.UUID) ([]db.GetApisByOwnerWalletIDRow, error) {
	return s.Repo.GetAPIsByOwnerID(ctx, ownerID)
}

func (s *Service) UpdateAPI(ctx context.Context, ownerID, apiID pgtype.UUID, req UpdateAPIRequest) (db.UpdateApiRow, error) {
	isOwner, err := s.Repo.IsApiOwner(ctx, db.IsApiOwnerParams{ID: apiID, OwnerWalletID: ownerID})
	if err != nil {
		return db.UpdateApiRow{}, errors.Wrap(err, "failed to check api ownership")
	}
	if !isOwner {
		return db.UpdateApiRow{}, errors.New("user is not the owner of the api")
	}

	tx, err := s.Repo.BeginTx(ctx)
	if err != nil {
		return db.UpdateApiRow{}, errors.Wrap(err, "failed to begin transaction")
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	txQueries := s.Repo.WithTx(tx)

	api, err := txQueries.GetApiByID(ctx, apiID)
	if err != nil {
		return db.UpdateApiRow{}, errors.Wrap(err, "failed to get api for update")
	}

	updateParams := db.UpdateApiParams{
		ID:               apiID,
		Name:             api.Name,
		Description:      api.Description,
		BaseUrl:          api.BaseUrl,
		DocumentationUrl: api.DocumentationUrl,
		AuthType:         api.AuthType,
		AuthHeaderName:   api.AuthHeaderName,
		AuthValue:        api.AuthValue,
		Tags:             api.Tags,
	}

	if req.Name != nil {
		updateParams.Name = *req.Name
	}
	if req.Description != nil {
		updateParams.Description = *req.Description
	}
	if req.BaseUrl != nil {
		updateParams.BaseUrl = *req.BaseUrl
	}
	if req.DocumentationUrl != nil {
		updateParams.DocumentationUrl = utils.StringToPgText(req.DocumentationUrl)
	}
	if req.AuthType != nil {
		updateParams.AuthType = pgtype.Text{String: *req.AuthType, Valid: true}
	}
	if req.AuthHeaderName != nil {
		updateParams.AuthHeaderName = pgtype.Text{String: *req.AuthHeaderName, Valid: true}
	}
	if req.AuthValue != nil {
		updateParams.AuthValue = pgtype.Text{String: *req.AuthValue, Valid: true}
	}
	if req.Tags != nil {
		updateParams.Tags = req.Tags
	}

	updatedAPI, err := txQueries.UpdateApi(ctx, updateParams)
	if err != nil {
		return db.UpdateApiRow{}, errors.Wrap(err, "failed to update api")
	}

	if req.Methods != nil && len(req.Methods) > 0 {
		if err := txQueries.DeleteMethodsByApiID(ctx, apiID); err != nil {
			return db.UpdateApiRow{}, errors.Wrap(err, "failed to delete old methods")
		}

		for _, method := range req.Methods {
			callPrice := pgtype.Numeric{}
			if err := callPrice.Scan(method.CallPrice); err != nil {
				return db.UpdateApiRow{}, errors.Wrapf(err, "invalid call_price: %s", method.CallPrice)
			}

			methodParams := db.CreateApiMethodParams{
				ApiID:       apiID,
				HttpMethod:  method.Method,
				Endpoint:    method.Endpoint,
				Summary:     pgtype.Text{String: method.Summary, Valid: method.Summary != ""},
				Description: pgtype.Text{String: method.Description, Valid: method.Description != ""},
				CallPrice:   callPrice,
				Tags:        method.Tags,
			}

			createdMethod, err := txQueries.CreateApiMethod(ctx, methodParams)
			if err != nil {
				return db.UpdateApiRow{}, errors.Wrapf(err, "failed to create method %s %s", method.Method, method.Endpoint)
			}

			for i, param := range method.Parameters {
				paramParams := db.CreateMethodParameterParams{
					MethodID:      createdMethod.ID,
					Name:          param.Name,
					ParameterType: param.Type,
					ParameterIn:   param.In,
					Required:      pgtype.Bool{Bool: param.Required, Valid: true},
					Description:   pgtype.Text{String: param.Description, Valid: param.Description != ""},
					DefaultValue:  pgtype.Text{String: param.DefaultValue, Valid: param.DefaultValue != ""},
					DisplayOrder:  pgtype.Int4{Int32: int32(i), Valid: true},
				}

				_, err := txQueries.CreateMethodParameter(ctx, paramParams)
				if err != nil {
					return db.UpdateApiRow{}, errors.Wrapf(err, "failed to create parameter %s", param.Name)
				}
			}

			for statusCode, response := range method.Responses {
				responseParams := db.CreateMethodResponseParams{
					MethodID:    createdMethod.ID,
					StatusCode:  statusCode,
					Description: pgtype.Text{String: response.Description, Valid: response.Description != ""},
				}

				_, err := txQueries.CreateMethodResponse(ctx, responseParams)
				if err != nil {
					return db.UpdateApiRow{}, errors.Wrapf(err, "failed to create response %s", statusCode)
				}
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return db.UpdateApiRow{}, errors.Wrap(err, "failed to commit transaction")
	}

	go s.generateAndSaveEmbedding(context.Background(), updatedAPI.ID, updatedAPI.Name, updatedAPI.Description, updatedAPI.Tags)

	return updatedAPI, nil
}

func (s *Service) DeleteAPI(ctx context.Context, ownerID, apiID pgtype.UUID) error {
	isOwner, err := s.Repo.IsApiOwner(ctx, db.IsApiOwnerParams{ID: apiID, OwnerWalletID: ownerID})
	if err != nil {
		return errors.Wrap(err, "failed to check api ownership")
	}
	if !isOwner {
		return errors.New("user is not the owner of the api")
	}

	return s.Repo.DeleteAPI(ctx, apiID)
}

func (s *Service) GetAPIs(ctx context.Context, limit, offset int32) ([]db.GetApisRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return s.Repo.GetAPIs(ctx, db.GetApisParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (s *Service) CheckAPIOwnership(ctx context.Context, ownerID pgtype.UUID, apiID pgtype.UUID) (bool, error) {
	return s.Repo.IsApiOwner(ctx, db.IsApiOwnerParams{
		ID:            apiID,
		OwnerWalletID: ownerID,
	})
}

func (s *Service) SearchAPIs(ctx context.Context, query string, limit int32) ([]db.SearchApisSemanticRow, error) {
	if query == "" {
		return nil, errors.New("query cannot be empty")
	}

	if limit <= 0 || limit > 100 {
		limit = 10
	}

	embedding, err := s.openAI.GenerateEmbedding(ctx, query)
	if err != nil {
		s.log.Error("Failed to generate embedding for search", zap.Error(err))
		return nil, errors.Wrap(err, "failed to generate embedding")
	}

	embeddingVec := formatEmbeddingForPostgres(embedding)

	results, err := s.Repo.SearchAPIsSemantic(ctx, db.SearchApisSemanticParams{
		Embedding: embeddingVec,
		Limit:     limit,
	})
	
	if err != nil {
		s.log.Warn("Semantic search failed", zap.Error(err))
		return nil, err
	}
	
	s.log.Info("Semantic search completed",
		zap.String("query", query),
		zap.Int("results", len(results)))
	
	return results, nil
}

func (s *Service) PopulateEmbeddings(ctx context.Context) error {
	s.log.Info("Starting embedding population for APIs without embeddings")

	apis, err := s.Repo.GetApisWithoutEmbeddings(ctx, 1000)
	if err != nil {
		return errors.Wrap(err, "failed to get APIs")
	}

	if len(apis) == 0 {
		s.log.Info("All APIs already have embeddings, skipping generation")
		return nil
	}

	s.log.Info("Found APIs without embeddings", zap.Int("count", len(apis)))

	for i, api := range apis {
		s.log.Debug("Generating embedding for API",
			zap.Int("index", i+1),
			zap.Int("total", len(apis)),
			zap.String("name", api.Name))

		if err := s.generateAndSaveEmbeddingSync(ctx, api.ID, api.Name, api.Description, api.Tags); err != nil {
			s.log.Error("Failed to generate embedding for API",
				zap.String("name", api.Name),
				zap.Error(err))
			continue
		}
	}

	s.log.Info("✅ Embedding population completed", zap.Int("generated", len(apis)))
	return nil
}

func (s *Service) generateAndSaveEmbedding(ctx context.Context, apiID pgtype.UUID, name, description string, tags []string) {
	if err := s.generateAndSaveEmbeddingSync(ctx, apiID, name, description, tags); err != nil {
		s.log.Error("Failed to generate and save embedding",
			zap.String("name", name),
			zap.Error(err))
	}
}

func (s *Service) generateAndSaveEmbeddingSync(ctx context.Context, apiID pgtype.UUID, name, description string, tags []string) error {
	text := fmt.Sprintf("%s. %s. Tags: %s", name, description, strings.Join(tags, ", "))

	embedding, err := s.openAI.GenerateEmbedding(ctx, text)
	if err != nil {
		return errors.Wrap(err, "failed to generate embedding")
	}

	embeddingVec := formatEmbeddingForPostgres(embedding)

	if err := s.Repo.UpdateAPIEmbedding(ctx, db.UpdateApiEmbeddingParams{
		ID:        apiID,
		Embedding: embeddingVec,
	}); err != nil {
		return errors.Wrap(err, "failed to save embedding")
	}

	s.log.Debug("Generated and saved embedding",
		zap.String("name", name))

	return nil
}

func formatEmbeddingForPostgres(embedding []float32) pgvector.Vector {
	return pgvector.NewVector(embedding)
}

func (s *Service) GetMethodByID(ctx context.Context, methodID pgtype.UUID) (db.GetMethodByIDRow, error) {
	return s.Repo.GetMethodByID(ctx, methodID)
}

func (s *Service) GetAPIByMethodID(ctx context.Context, methodID pgtype.UUID) (db.GetApiByIDRow, error) {
	method, err := s.Repo.GetMethodByID(ctx, methodID)
	if err != nil {
		return db.GetApiByIDRow{}, errors.Wrap(err, "failed to get method")
	}

	return s.Repo.GetAPIByID(ctx, method.ApiID)
}

func (s *Service) GetWalletByID(ctx context.Context, walletID pgtype.UUID) (db.GetWalletByIDRow, error) {
	return s.Repo.GetWalletByID(ctx, walletID)
}
