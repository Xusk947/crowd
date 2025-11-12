-- name: CreatePaymentSession :one
insert into core.payment_sessions (method_id, request_params, amount_required, recipient_wallet, network, payment_link, user_message, expires_at)
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning *;

-- name: GetPaymentSessionByID :one
select * from core.payment_sessions
where id = $1;

-- name: UpdatePaymentSessionStatus :exec
update core.payment_sessions
set status = $2, updated_at = now()
where id = $1;

-- name: CompletePaymentSession :exec
update core.payment_sessions
set status = 'completed',
    transaction_hash = $2,
    completed_at = now(),
    updated_at = now()
where id = $1;

-- name: ExpirePaymentSessions :exec
update core.payment_sessions
set status = 'expired', updated_at = now()
where status = 'pending' and expires_at < now();

-- name: GetPendingPaymentSessionsByMethodID :many
select * from core.payment_sessions
where method_id = $1 and status = 'pending'
order by created_at desc;
