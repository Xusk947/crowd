package core

import (
	db "fiber-di-server-template/db/gen/queries.go"
	"github.com/jackc/pgx/v5/pgtype"
	"time"
)

type apiResponse struct {
	ID               pgtype.UUID `json:"id"`
	OwnerWalletID    pgtype.UUID `json:"owner_wallet_id"`
	Name             string      `json:"name"`
	Description      string      `json:"description"`
	BaseUrl          string      `json:"base_url"`
	DocumentationUrl *string     `json:"documentation_url,omitempty"`
	AuthType         *string     `json:"auth_type,omitempty"`
	AuthValue        *string     `json:"auth_value,omitempty"`
	AuthHeaderName   *string     `json:"auth_header_name,omitempty"`
	Tags             []string    `json:"tags,omitempty"`
	IsRealOwner      bool        `json:"is_real_owner"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type apiDetailResponse struct {
	ID               pgtype.UUID         `json:"id"`
	OwnerWalletID    pgtype.UUID         `json:"owner_wallet_id"`
	Name             string              `json:"name"`
	Description      string              `json:"description"`
	BaseUrl          string              `json:"base_url"`
	DocumentationUrl *string             `json:"documentation_url,omitempty"`
	AuthType         *string             `json:"auth_type,omitempty"`
	AuthValue        *string             `json:"auth_value,omitempty"`
	AuthHeaderName   *string             `json:"auth_header_name,omitempty"`
	Tags             []string            `json:"tags,omitempty"`
	IsRealOwner      bool                `json:"is_real_owner"`
	IsVerified       bool                `json:"is_verified"`
	IsActive         bool                `json:"is_active"`
	Methods          []apiMethodResponse `json:"methods,omitempty"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}

type apiMethodResponse struct {
	ID          pgtype.UUID               `json:"id"`
	HttpMethod  string                    `json:"http_method"`
	Endpoint    string                    `json:"endpoint"`
	Summary     *string                   `json:"summary,omitempty"`
	Description *string                   `json:"description,omitempty"`
	CallPrice   string                    `json:"call_price"`
	Tags        []string                  `json:"tags,omitempty"`
	Parameters  []methodParameterResponse `json:"parameters,omitempty"`
	Responses   []methodResponseResponse  `json:"responses,omitempty"`
	PaymentInfo *paymentInfoResponse      `json:"payment_info,omitempty"`
	CreatedAt   time.Time                 `json:"created_at"`
	UpdatedAt   time.Time                 `json:"updated_at"`
}

type paymentInfoResponse struct {
	RecipientWallet string `json:"recipient_wallet"`
	Network         string `json:"network"`
}

type methodParameterResponse struct {
	ID           pgtype.UUID `json:"id"`
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	In           string      `json:"in"`
	Required     bool        `json:"required"`
	Description  *string     `json:"description,omitempty"`
	DefaultValue *string     `json:"default_value,omitempty"`
	DisplayOrder int32       `json:"display_order"`
}

type methodResponseResponse struct {
	ID          pgtype.UUID `json:"id"`
	StatusCode  string      `json:"status_code"`
	Description *string     `json:"description,omitempty"`
}

type apiRow interface {
	db.CreateApiRow | db.GetApiByIDRow | db.GetApisByOwnerWalletIDRow | db.GetApisRow | db.UpdateApiRow
}

func apiToResponse[T apiRow](api T) apiResponse {
	var result apiResponse

	switch a := any(api).(type) {
	case db.CreateApiRow:
		result = convertToResponse(a.ID, a.OwnerWalletID, a.Name, a.Description, a.BaseUrl, a.DocumentationUrl, a.AuthType, a.AuthHeaderName, a.AuthValue, a.Tags, a.IsRealOwner, a.CreatedAt, a.UpdatedAt)
	case db.GetApiByIDRow:
		result = convertToResponse(a.ID, a.OwnerWalletID, a.Name, a.Description, a.BaseUrl, a.DocumentationUrl, a.AuthType, a.AuthHeaderName, a.AuthValue, a.Tags, a.IsRealOwner, a.CreatedAt, a.UpdatedAt)
	case db.GetApisByOwnerWalletIDRow:
		result = convertToResponse(a.ID, a.OwnerWalletID, a.Name, a.Description, a.BaseUrl, a.DocumentationUrl, a.AuthType, a.AuthHeaderName, a.AuthValue, a.Tags, a.IsRealOwner, a.CreatedAt, a.UpdatedAt)
	case db.GetApisRow:
		result = convertToResponse(a.ID, a.OwnerWalletID, a.Name, a.Description, a.BaseUrl, a.DocumentationUrl, a.AuthType, a.AuthHeaderName, a.AuthValue, a.Tags, a.IsRealOwner, a.CreatedAt, a.UpdatedAt)
	case db.UpdateApiRow:
		result = convertToResponse(a.ID, a.OwnerWalletID, a.Name, a.Description, a.BaseUrl, a.DocumentationUrl, a.AuthType, a.AuthHeaderName, a.AuthValue, a.Tags, a.IsRealOwner, a.CreatedAt, a.UpdatedAt)
	}

	return result
}

func convertToResponse(
	id, ownerWalletID pgtype.UUID,
	name, description, baseUrl string,
	documentationUrl, authType, authHeaderName, authValue pgtype.Text,
	tags []string,
	isRealOwner pgtype.Bool,
	createdAt, updatedAt pgtype.Timestamptz,
) apiResponse {
	var docURL *string
	if documentationUrl.Valid {
		docURL = &documentationUrl.String
	}

	var authT *string
	if authType.Valid {
		authT = &authType.String
	}

	var authH *string
	if authHeaderName.Valid {
		authH = &authHeaderName.String
	}

	var authV *string
	if authValue.Valid {
		authV = &authValue.String
	}

	return apiResponse{
		ID:               id,
		OwnerWalletID:    ownerWalletID,
		Name:             name,
		Description:      description,
		BaseUrl:          baseUrl,
		DocumentationUrl: docURL,
		AuthType:         authT,
		AuthValue:        authV,
		AuthHeaderName:   authH,
		Tags:             tags,
		IsRealOwner:      isRealOwner.Bool,
		CreatedAt:        createdAt.Time,
		UpdatedAt:        updatedAt.Time,
	}
}

type MethodParameter struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	Description  string `json:"description,omitempty"`
	In           string `json:"in"`
	DefaultValue string `json:"default_value,omitempty"`
}

type MethodResponse struct {
	Description string `json:"description"`
}

type APIMethod struct {
	Method      string                    `json:"method"`
	Endpoint    string                    `json:"endpoint"`
	Summary     string                    `json:"summary"`
	Description string                    `json:"description,omitempty"`
	CallPrice   string                    `json:"call_price"`
	Parameters  []MethodParameter         `json:"parameters,omitempty"`
	Responses   map[string]MethodResponse `json:"responses,omitempty"`
	Tags        []string                  `json:"tags,omitempty"`
}

type CreateAPIRequest struct {
	Name             string      `json:"name"`
	Description      string      `json:"description"`
	BaseUrl          string      `json:"base_url"`
	DocumentationUrl string      `json:"documentation_url,omitempty"`
	AuthType         string      `json:"auth_type"`
	AuthValue        string      `json:"auth_value,omitempty"`
	AuthHeaderName   string      `json:"auth_header_name"`
	Tags             []string    `json:"tags,omitempty"`
	Methods          []APIMethod `json:"methods,omitempty"`
}

type UpdateAPIRequest struct {
	Name             *string     `json:"name,omitempty"`
	Description      *string     `json:"description,omitempty"`
	BaseUrl          *string     `json:"base_url,omitempty"`
	DocumentationUrl *string     `json:"documentation_url,omitempty"`
	AuthType         *string     `json:"auth_type,omitempty"`
	AuthValue        *string     `json:"auth_value,omitempty"`
	AuthHeaderName   *string     `json:"auth_header_name,omitempty"`
	Tags             []string    `json:"tags,omitempty"`
	Methods          []APIMethod `json:"methods,omitempty"`
}

type APIDetail struct {
	API     db.GetApiByIDRow
	Methods []APIMethodDetail
	Wallet  *db.GetWalletByIDRow
}

type APIMethodDetail struct {
	Method     db.GetMethodsByApiIDRow
	Parameters []db.MethodParameter
	Responses  []db.CoreApiMethodResponse
}

type CheckOwnershipResponse struct {
	IsOwner bool `json:"is_owner"`
}

func apiDetailToResponse(detail *APIDetail) apiDetailResponse {
	var docURL *string
	if detail.API.DocumentationUrl.Valid {
		docURL = &detail.API.DocumentationUrl.String
	}

	var authT *string
	if detail.API.AuthType.Valid {
		authT = &detail.API.AuthType.String
	}

	var authH *string
	if detail.API.AuthHeaderName.Valid {
		authH = &detail.API.AuthHeaderName.String
	}

	var authV *string
	if detail.API.AuthValue.Valid {
		authV = &detail.API.AuthValue.String
	}

	var methods []apiMethodResponse
	for _, m := range detail.Methods {
		var summary *string
		if m.Method.Summary.Valid {
			summary = &m.Method.Summary.String
		}

		var desc *string
		if m.Method.Description.Valid {
			desc = &m.Method.Description.String
		}

		var params []methodParameterResponse
		for _, p := range m.Parameters {
			var pDesc *string
			if p.Description.Valid {
				pDesc = &p.Description.String
			}

			var pDefault *string
			if p.DefaultValue.Valid {
				pDefault = &p.DefaultValue.String
			}

			params = append(params, methodParameterResponse{
				ID:           p.ID,
				Name:         p.Name,
				Type:         p.ParameterType,
				In:           p.ParameterIn,
				Required:     p.Required.Bool,
				Description:  pDesc,
				DefaultValue: pDefault,
				DisplayOrder: p.DisplayOrder.Int32,
			})
		}

		var resps []methodResponseResponse
		for _, r := range m.Responses {
			var rDesc *string
			if r.Description.Valid {
				rDesc = &r.Description.String
			}

			resps = append(resps, methodResponseResponse{
				ID:          r.ID,
				StatusCode:  r.StatusCode,
				Description: rDesc,
			})
		}

		var paymentInfo *paymentInfoResponse
		if detail.Wallet != nil {
			paymentInfo = &paymentInfoResponse{
				RecipientWallet: detail.Wallet.WalletAddress,
				Network:         detail.Wallet.Network,
			}
		}

		methods = append(methods, apiMethodResponse{
			ID:          m.Method.ID,
			HttpMethod:  m.Method.HttpMethod,
			Endpoint:    m.Method.Endpoint,
			Summary:     summary,
			Description: desc,
			CallPrice:   m.Method.CallPrice.Int.String(),
			Tags:        m.Method.Tags,
			Parameters:  params,
			Responses:   resps,
			PaymentInfo: paymentInfo,
			CreatedAt:   m.Method.CreatedAt.Time,
			UpdatedAt:   m.Method.UpdatedAt.Time,
		})
	}

	return apiDetailResponse{
		ID:               detail.API.ID,
		OwnerWalletID:    detail.API.OwnerWalletID,
		Name:             detail.API.Name,
		Description:      detail.API.Description,
		BaseUrl:          detail.API.BaseUrl,
		DocumentationUrl: docURL,
		AuthType:         authT,
		AuthValue:        authV,
		AuthHeaderName:   authH,
		Tags:             detail.API.Tags,
		IsRealOwner:      detail.API.IsRealOwner.Bool,
		IsVerified:       detail.API.IsVerified.Bool,
		IsActive:         detail.API.IsActive.Bool,
		Methods:          methods,
		CreatedAt:        detail.API.CreatedAt.Time,
		UpdatedAt:        detail.API.UpdatedAt.Time,
	}
}
