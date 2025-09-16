-- name: CreateFeed :one
INSERT INTO feeds (id,created_at,updated_at,name,url,user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT
feeds.id as feeds_id,
feeds.name as feeds_name,
feeds.url as feeds_url,
feeds.created_at as feeds_created_at,
feeds.updated_at as feeds_updated_at,
users.name as user_name,
users.id as user_id
FROM feeds,users
WHERE feeds.user_id = users.id;

-- name: GetFeedForUrl :one
SELECT * FROM feeds
WHERE $1 = url;