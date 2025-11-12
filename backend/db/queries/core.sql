-- name: CreateApi :one
insert into core.apis (owner_wallet_id,
                       name,
                       description,
                       base_url,
                       documentation_url,
                       auth_type,
                       auth_header_name,
                       auth_value,
                       tags)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, total_calls, total_earnings, is_verified, is_active, created_at, updated_at;

-- name: GetApiByID :one
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at
from core.apis
where id = $1;

-- name: GetApisByOwnerWalletID :many
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at
from core.apis
where owner_wallet_id = $1;

-- name: GetApis :many
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at
from core.apis
order by created_at desc
limit $1 offset $2;

-- name: UpdateApi :one
update core.apis
set name              = $2,
    description       = $3,
    base_url          = $4,
    documentation_url = $5,
    auth_type         = $6,
    auth_header_name  = $7,
    auth_value        = $8,
    tags              = $9
where id = $1
returning id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at;

-- name: UpdateApiEmbedding :exec
update core.apis
set embedding = $2
where id = $1;

-- name: DeleteApi :exec
delete from core.apis
where id = $1;

-- name: IsApiOwner :one
select exists (select 1
               from core.apis
               where id = $1
                 and owner_wallet_id = $2);

-- LLM Search

-- name: SearchApisByTags :many
-- looking for tags like ['weather', 'json']
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at
from core.apis
where tags @> $1
limit $2;

-- name: SearchApisFTS :many
-- looking for key-words like 'weather & json'
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at,
       ts_rank(search_vector, to_tsquery('english', $1)) as relevance
from core.apis
where search_vector @@ to_tsquery('english', $1)
order by relevance desc
limit $2;

-- name: SearchApisSemantic :many
-- looking for semantic similarity (like MCP - no is_active filter)
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at,
       (embedding <=> $1) as distance
from core.apis
where embedding is not null
order by embedding <=> $1
limit $2;

-- name: GetApisWithoutEmbeddings :many
-- get APIs that don't have embeddings yet
select id, owner_wallet_id, name, description, base_url, documentation_url, auth_type, auth_header_name, auth_value, tags, is_real_owner, is_verified, is_active, created_at, updated_at
from core.apis
where embedding is null
order by created_at desc
limit $1;

-- API Methods

-- name: CreateApiMethod :one
insert into core.api_methods (api_id, http_method, endpoint, summary, description, call_price, tags)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, api_id, http_method, endpoint, summary, description, call_price, tags, created_at, updated_at;

-- name: GetMethodsByApiID :many
select id, api_id, http_method, endpoint, summary, description, call_price, tags, created_at, updated_at
from core.api_methods
where api_id = $1
order by created_at;

-- name: GetMethodByID :one
select id, api_id, http_method, endpoint, summary, description, call_price, tags, created_at, updated_at
from core.api_methods
where id = $1;

-- name: DeleteMethodsByApiID :exec
delete from core.api_methods
where api_id = $1;

-- Method Parameters

-- name: CreateMethodParameter :one
insert into method_parameters (method_id, name, parameter_type, parameter_in, required, description, default_value, display_order)
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning id, method_id, name, parameter_type, parameter_in, required, description, default_value, display_order, created_at;

-- name: GetParametersByMethodID :many
select id, method_id, name, parameter_type, parameter_in, required, description, default_value, display_order, created_at
from method_parameters
where method_id = $1
order by display_order, created_at;

-- name: DeleteParametersByMethodID :exec
delete from method_parameters
where method_id = $1;

-- Method Responses

-- name: CreateMethodResponse :one
insert into core.api_method_responses (method_id, status_code, description)
values ($1, $2, $3)
returning id, method_id, status_code, description, created_at;

-- name: GetResponsesByMethodID :many
select id, method_id, status_code, description, created_at
from core.api_method_responses
where method_id = $1
order by status_code;

-- name: DeleteResponsesByMethodID :exec
delete from core.api_method_responses
where method_id = $1;

-- API Calls Log

-- name: CreateApiCallLog :one
insert into core.api_calls_log (api_id, method_id, caller_id, request_params, request_headers, request_body, response_status, response_body, response_time_ms, price_paid, transaction_signature, ip_address, user_agent)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
returning id, api_id, method_id, caller_id, price_paid, transaction_signature, called_at;

-- name: GetApiCallLogByTransaction :one
select id, api_id, method_id, caller_id, price_paid, transaction_signature, called_at
from core.api_calls_log
where transaction_signature = $1
limit 1;

-- name: UpdateApiMethodStats :exec
update core.api_methods
set call_count = call_count + 1,
    total_earnings = total_earnings + $2
where id = $1;

-- name: UpdateApiStats :exec
update core.apis
set total_calls = total_calls + 1,
    total_earnings = total_earnings + $2
where id = $1;