-- migrate:up

create table if not exists solana.api_tokens
(
    id          uuid primary key         default uuidv7(),
    wallet_id   uuid        not null references solana.wallets (id) on delete cascade,
    token       text        not null unique,
    name        text        not null,
    last_used   timestamptz,
    is_active   boolean                  default true,
    created_at  timestamptz              default now(),
    expires_at  timestamptz
);

create index idx_api_tokens_wallet_id on solana.api_tokens (wallet_id);
create index idx_api_tokens_token on solana.api_tokens (token);
create index idx_api_tokens_is_active on solana.api_tokens (is_active);

comment on table solana.api_tokens is 'API tokens for wallet authentication without JWT';

create table if not exists core.api_token_logs
(
    id                uuid primary key default uuidv7(),
    token_id          uuid not null references solana.api_tokens (id) on delete cascade,
    api_id            uuid references core.apis (id) on delete set null,
    method_id         uuid references core.api_methods (id) on delete set null,
    endpoint          text,
    request_method    text,
    status_code       int,
    response_time_ms  int,
    ip_address        inet,
    user_agent        text,
    created_at        timestamptz      default now()
);

create index idx_api_token_logs_token_id on core.api_token_logs (token_id);
create index idx_api_token_logs_created_at on core.api_token_logs (created_at);

comment on table core.api_token_logs is 'Usage logs for API tokens';

-- migrate:down

drop table if exists core.api_token_logs;
drop table if exists solana.api_tokens;
