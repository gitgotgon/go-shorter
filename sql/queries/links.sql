-- name: CreateLink :one
INSERT INTO links (
    short_code,
    original_url,
    created_at,
    updated_at,
    expires_at
)
VALUES ($1, $2, $3, $4, $5)
RETURNING
    id,
    short_code,
    original_url,
    created_at,
    updated_at,
    expires_at,
    active;
