-- name: CreateAccount :one
INSERT INTO accounts (document_number)
VALUES ($1)
RETURNING account_id, document_number, created_at;

-- name: GetAccountByID :one
SELECT account_id, document_number, created_at
FROM accounts
WHERE account_id = $1;
