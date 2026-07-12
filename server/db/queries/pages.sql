-- name: GetPageBySlug :one
SELECT * FROM pages
WHERE slug = $1;

-- name: ListPages :many
SELECT * FROM pages
ORDER BY title;

-- name: CreatePage :one
INSERT INTO pages (slug, title, content)
VALUES ($1, $2, $3)
RETURNING *;
