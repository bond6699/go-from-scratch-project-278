-- name: CreateLink :one
INSERT INTO links (
    original_url,
    short_name,
    short_url
) 
VALUES ($1, $2, $3)
RETURNING id, created_at, original_url, short_name, short_url;


-- name: GetLink :one
SELECT id, created_at, original_url, short_name, short_url
FROM links
WHERE id = $1;

-- name: GetLinks :many
SELECT id, created_at, original_url, short_name, short_url
FROM links
ORDER BY id;

-- name: GetLinksPage :many
SELECT id, created_at, original_url, short_name, short_url
FROM links
ORDER BY id
LIMIT $1
OFFSET $2;


-- name: UpdateLink :one
UPDATE links
SET
    original_url = $1,
    short_name = $2
WHERE id = $3
RETURNING id, original_url, short_name, short_url;


-- name: DeleteLink :execrows
DELETE FROM links
WHERE id = $1;