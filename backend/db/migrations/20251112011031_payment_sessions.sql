-- migrate:up

create table if not exists core.payment_sessions
(
    id                  uuid primary key default uuidv7(),
    method_id           uuid not null references core.api_methods (id) on delete cascade,
    request_params      jsonb,
    amount_required     numeric not null,
    recipient_wallet    text not null,
    network             text not null,
    status              text not null default 'pending',
    payment_link        text not null,
    transaction_hash    text,
    user_message        text,
    expires_at          timestamptz not null,
    created_at          timestamptz default now(),
    updated_at          timestamptz default now(),
    completed_at        timestamptz,
    
    constraint valid_status check (status in ('pending', 'completed', 'expired', 'cancelled'))
);

create index idx_payment_sessions_status on core.payment_sessions (status);
create index idx_payment_sessions_expires_at on core.payment_sessions (expires_at);
create index idx_payment_sessions_method_id on core.payment_sessions (method_id);

comment on table core.payment_sessions is 'Payment sessions for user-initiated payments via Solana Pay links';
comment on column core.payment_sessions.payment_link is 'Solana Pay link for user to scan/click';
comment on column core.payment_sessions.user_message is 'Message to show to user in chat';

-- migrate:down

drop table if exists core.payment_sessions;
