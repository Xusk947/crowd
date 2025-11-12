-- migrate:up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS "solana";

CREATE TABLE solana.wallets
(
    id             UUID PRIMARY KEY         DEFAULT uuidv7(),
    wallet_address TEXT NOT NULL,
    network        TEXT NOT NULL CHECK (network IN ('mainnet', 'devnet', 'testnet')),
    proof_type     TEXT,
    proof_value    TEXT,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (wallet_address, network)
);

create table if not exists solana.refresh_tokens
(
    id         uuid primary key default uuidv7(),
    wallet_id  uuid        not null references solana.wallets (id) on delete cascade,
    token      text        not null unique,
    expires_at timestamptz not null,
    created_at timestamptz      default now(),
    revoked    boolean          default false,
    revoked_at timestamptz
);

create index idx_refresh_tokens_wallet_id on solana.refresh_tokens (wallet_id);
create index idx_refresh_tokens_token on solana.refresh_tokens (token);

comment on table solana.refresh_tokens is 'Refresh tokens for JWT authentication';


-- migrate:down

DROP TABLE IF EXISTS solana.refresh_tokens;
DROP TABLE IF EXISTS solana.wallets;
DROP SCHEMA IF EXISTS solana cascade;
DROP EXTENSION IF EXISTS pgcrypto;
