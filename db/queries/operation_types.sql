-- name: GetOperationTypeByID :one
SELECT operation_type_id, description, is_debit
FROM operation_types
WHERE operation_type_id = $1;
