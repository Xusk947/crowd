package apikeys

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreateAPIKeyRequest struct {
	Name      string  `json:"name"`
	ExpiresAt *string `json:"expires_at,omitempty"`
}

type APIKeyResponse struct {
	ID        pgtype.UUID `json:"id"`
	Name      string      `json:"name"`
	Token     string      `json:"token,omitempty"`
	LastUsed  *time.Time  `json:"last_used,omitempty"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	ExpiresAt *time.Time  `json:"expires_at,omitempty"`
}

type APIKeyLogResponse struct {
	ID             pgtype.UUID `json:"id"`
	Endpoint       *string     `json:"endpoint,omitempty"`
	RequestMethod  *string     `json:"request_method,omitempty"`
	StatusCode     *int32      `json:"status_code,omitempty"`
	ResponseTimeMs *int32      `json:"response_time_ms,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}
