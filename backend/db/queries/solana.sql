-- name: CreateWallet :exec
INSERT INTO solana.wallets (wallet_address, network, proof_type, proof_value) VALUES ($1, $2, $3, $4);

-- name: GetWallet :one
SELECT * FROM solana.wallets WHERE wallet_address = $1 AND network = $2;

-- name: GetWalletByID :one
select id, wallet_address, network, created_at from solana.wallets where id = $1;

-- name: CreateRefreshToken :one
insert into solana.refresh_tokens (wallet_id, token, expires_at)
values ($1, $2, $3)
returning *;

-- name: GetRefreshToken :one
select * from solana.refresh_tokens
where token = $1 and revoked = false and expires_at > now();

-- name: RevokeRefreshToken :exec
update solana.refresh_tokens
set revoked = true, revoked_at = now()
where token = $1;

-- name: RevokeUserRefreshTokens :exec
update solana.refresh_tokens
set revoked = true, revoked_at = now()
where wallet_id = $1 and revoked = false;
