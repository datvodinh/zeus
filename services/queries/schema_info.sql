-- name: GetSchemaInfo :one
SELECT id, note FROM schema_info WHERE id = $1;
