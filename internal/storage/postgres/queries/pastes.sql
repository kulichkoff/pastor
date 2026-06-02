-- name: CreatePaste :exec
INSERT INTO pastes (
    slug,
    title,
    content_hash,
    content_size,
    tags,
    category,
    expires_at
) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: FindPasteBySlug :one
SELECT * FROM pastes
WHERE slug = $1;
