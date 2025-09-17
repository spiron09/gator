-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id,created_at,updated_at,user_id,feed_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
) 
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds
ON inserted_feed_follow.feed_id = feeds.id
INNER JOIN users
ON inserted_feed_follow.user_id = users.id;

-- name: GetFeedFollowsForUser :many
WITH current_user_data AS (
    SELECT *
    FROM feed_follows
    WHERE $1 = feed_follows.user_id
)
SELECT 
feeds.name as feed_name,
users.name as user_name
FROM current_user_data
INNER JOIN feeds
ON current_user_data.feed_id = feeds.id
INNER JOIN users
ON current_user_data.user_id = users.id;

-- name: DeleteFeedFollowForUser :exec
DELETE FROM feed_follows
WHERE user_id=$1 AND feed_id=$2;