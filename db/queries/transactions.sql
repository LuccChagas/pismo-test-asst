-- name: CreateTransaction :one
INSERT INTO transactions (account_id, operation_type_id, amount, event_date)
VALUES ($1, $2, $3, $4)
RETURNING transaction_id, account_id, operation_type_id, amount, event_date;
