-- migrate:up

create table if not exists core.pending_operations
(
    id                  uuid primary key default uuidv7(),
    wallet_id           uuid not null references solana.wallets (id) on delete cascade,
    operation_type      text not null check (operation_type in ('payment', 'approval', 'signature')),
    status              text not null default 'pending' check (status in ('pending', 'approved', 'rejected', 'expired', 'completed')),
    
    -- Operation data
    method_id           uuid references core.api_methods (id) on delete set null,
    required_amount     decimal(20, 9),
    recipient_wallet    text,
    network             text,
    
    -- Result data
    transaction_signature text,
    result_data         jsonb,
    error_message       text,
    
    -- Metadata
    expires_at          timestamptz not null,
    created_at          timestamptz default now(),
    updated_at          timestamptz default now(),
    completed_at        timestamptz
);

create index idx_pending_operations_wallet_id on core.pending_operations (wallet_id);
create index idx_pending_operations_status on core.pending_operations (status);
create index idx_pending_operations_expires_at on core.pending_operations (expires_at);

comment on table core.pending_operations is 'Pending operations waiting for user action (payment, approval, etc)';

-- migrate:down

drop table if exists core.pending_operations;
