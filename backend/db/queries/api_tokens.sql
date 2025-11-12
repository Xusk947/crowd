-- name: CreateApiToken :one
insert into solana.api_tokens (wallet_id, token, name, expires_at)
values ($1, $2, $3, $4)
returning id, wallet_id, token, name, last_used, is_active, created_at, expires_at;

-- name: GetApiTokenByToken :one
select id, wallet_id, token, name, last_used, is_active, created_at, expires_at
from solana.api_tokens
where token = $1 and is_active = true and (expires_at is null or expires_at > now());

-- name: GetApiTokensByWalletID :many
select id, wallet_id, token, name, last_used, is_active, created_at, expires_at
from solana.api_tokens
where wallet_id = $1
order by created_at desc;

-- name: UpdateApiTokenLastUsed :exec
update solana.api_tokens
set last_used = now()
where id = $1;

-- name: DeactivateApiToken :exec
update solana.api_tokens
set is_active = false
where id = $1;

-- name: DeleteApiToken :exec
delete from solana.api_tokens
where id = $1 and wallet_id = $2;

-- name: CreateApiTokenLog :one
insert into core.api_token_logs (token_id, api_id, method_id, endpoint, request_method, status_code, response_time_ms, ip_address, user_agent)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id, token_id, created_at;

-- name: GetApiTokenLogsByTokenID :many
select id, token_id, api_id, method_id, endpoint, request_method, status_code, response_time_ms, ip_address, user_agent, created_at
from core.api_token_logs
where token_id = $1
order by created_at desc
limit $2 offset $3;
