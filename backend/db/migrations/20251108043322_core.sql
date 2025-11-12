-- migrate:up
CREATE EXTENSION IF NOT EXISTS vector;

CREATE SCHEMA IF NOT EXISTS "core";

CREATE OR REPLACE FUNCTION core.trigger_set_timestamp()
    RETURNS TRIGGER AS
$$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS core.apis
(
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    owner_wallet_id   UUID NOT NULL REFERENCES solana.wallets (id) ON DELETE CASCADE,

    name              TEXT NOT NULL,
    description       TEXT NOT NULL,

    base_url          TEXT NOT NULL,
    documentation_url TEXT,

    auth_type         VARCHAR(20)      DEFAULT 'none' CHECK ( auth_type IN ('none', 'bearer', 'basic', 'api_key', 'oauth2')),
    auth_header_name  VARCHAR(255)     DEFAULT 'Authorization',
    auth_value        TEXT,

    tags              TEXT[],
    
    is_real_owner     BOOLEAN          DEFAULT true,

    search_vector     TSVECTOR GENERATED ALWAYS AS (
        to_tsvector('english', name || ' ' || description)
        ) STORED,

    total_calls       BIGINT           DEFAULT 0,
    total_earnings    DECIMAL(20, 9)   DEFAULT 0,

    -- 1536 - OpenAI text-embedding-ada-002.
    embedding         vector(1536),
    is_verified       BOOLEAN          DEFAULT false,
    is_active         BOOLEAN          DEFAULT false,

    created_at        TIMESTAMPTZ      DEFAULT now(),
    updated_at        TIMESTAMPTZ      DEFAULT now()
);

CREATE TABLE IF NOT EXISTS core.api_methods
(
    id                   UUID PRIMARY KEY         DEFAULT uuidv7(),
    api_id               UUID        NOT NULL REFERENCES core.apis (id) ON DELETE CASCADE,

    http_method          VARCHAR(10) NOT NULL CHECK (http_method IN
                                                     ('GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD', 'OPTIONS')),
    endpoint             TEXT        NOT NULL,
    summary              TEXT,
    description          TEXT,

    call_price           DECIMAL(20, 9)           DEFAULT 0,
    
    tags                 TEXT[],

    request_body_type    VARCHAR(20)              DEFAULT 'none' CHECK (request_body_type IN ('none', 'json', 'form-data', 'text', 'xml')),
    request_body_schema  TEXT,
    request_body_example TEXT,

    response_schema      TEXT,
    response_example     TEXT,

    call_count           INTEGER                  DEFAULT 0,
    total_earnings       DECIMAL(20, 9)           DEFAULT 0,

    created_at           TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    embedding            vector(1536),

    CONSTRAINT unique_method_endpoint UNIQUE (api_id, http_method, endpoint)
);

CREATE TABLE method_parameters
(
    id             UUID PRIMARY KEY         DEFAULT uuidv7(),
    method_id      UUID         NOT NULL REFERENCES core.api_methods (id) ON DELETE CASCADE,

    -- Parameter details
    name           VARCHAR(100) NOT NULL,
    parameter_type VARCHAR(20)  NOT NULL CHECK (parameter_type IN ('string', 'number', 'integer', 'boolean', 'object', 'array', 'file')),
    parameter_in   VARCHAR(20)  NOT NULL CHECK (parameter_in IN ('query', 'path', 'body', 'header', 'formData')),
    required       BOOLEAN                  DEFAULT false,
    description    TEXT,
    default_value  TEXT,

    -- Order for display
    display_order  INTEGER                  DEFAULT 0,

    created_at     TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT unique_method_parameter UNIQUE (method_id, name, parameter_in)
);

CREATE INDEX idx_method_parameters_method_id ON method_parameters (method_id);
CREATE INDEX idx_method_parameters_in ON method_parameters (parameter_in);

CREATE TABLE core.api_method_responses
(
    id          UUID PRIMARY KEY         DEFAULT uuidv7(),
    method_id   UUID        NOT NULL REFERENCES core.api_methods (id) ON DELETE CASCADE,

    status_code VARCHAR(10) NOT NULL,
    description TEXT,

    created_at  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT unique_method_response UNIQUE (method_id, status_code)
);

CREATE INDEX idx_method_responses_method_id ON core.api_method_responses (method_id);

CREATE TABLE core.api_calls_log
(
    id                    UUID PRIMARY KEY         DEFAULT uuidv7(),
    api_id                UUID           NOT NULL REFERENCES core.apis (id) ON DELETE CASCADE,
    method_id             UUID           NOT NULL REFERENCES core.api_methods (id) ON DELETE CASCADE,
    caller_id             UUID           REFERENCES solana.wallets (id) ON DELETE SET NULL,

    -- Request details
    request_params        JSONB,
    request_headers       JSONB,
    request_body          TEXT,

    -- Response details
    response_status       INTEGER,
    response_body         TEXT,
    response_time_ms      INTEGER,

    -- Payment
    price_paid            DECIMAL(20, 9) NOT NULL,
    transaction_signature VARCHAR(100),

    -- Metadata
    ip_address            INET,
    user_agent            TEXT,

    -- Timestamps
    called_at             TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_api_calls_log_api_id ON core.api_calls_log (api_id);
CREATE INDEX idx_api_calls_log_method_id ON core.api_calls_log (method_id);
CREATE INDEX idx_api_calls_log_caller_id ON core.api_calls_log (caller_id);
CREATE INDEX idx_api_calls_log_called_at ON core.api_calls_log (called_at DESC);
CREATE INDEX idx_api_calls_log_transaction ON core.api_calls_log (transaction_signature);

CREATE TRIGGER set_timestamp
    BEFORE UPDATE
    ON core.apis
    FOR EACH ROW
EXECUTE FUNCTION core.trigger_set_timestamp();

CREATE INDEX idx_apis_owner_wallet_id ON core.apis (owner_wallet_id);
COMMENT ON INDEX core.idx_apis_owner_wallet_id IS 'Index for quick search in API by owner';

CREATE INDEX idx_apis_tags_gin ON core.apis USING GIN (tags);
COMMENT ON INDEX core.idx_apis_tags_gin IS 'Index for quick search in API by tags';

CREATE INDEX idx_apis_search_vector ON core.apis USING GIN (search_vector);
COMMENT ON INDEX core.idx_apis_search_vector IS 'Index for quick search in API by search vector';

CREATE INDEX idx_apis_embedding ON core.apis USING IVFFlat (embedding vector_cosine_ops) WITH (lists = 100);
COMMENT ON INDEX core.idx_apis_embedding IS 'Index for quick search in API by embedding';

-- Methods
CREATE INDEX IF NOT EXISTS apis_embedding_hnsw_idx
    ON core.apis USING hnsw (embedding vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);
COMMENT ON INDEX core.apis_embedding_hnsw_idx IS 'Index for quick search in API by embedding using HNSW';

CREATE INDEX IF NOT EXISTS api_methods_embedding_hnsw_idx
    ON core.api_methods USING hnsw (embedding vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);
COMMENT ON INDEX core.api_methods_embedding_hnsw_idx IS 'Index for quick search in API by embedding using HNSW';
-- migrate:down
DROP SCHEMA IF EXISTS "core" cascade;

DROP EXTENSION IF EXISTS vector;
