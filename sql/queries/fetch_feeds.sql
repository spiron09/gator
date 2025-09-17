-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched=$2, updated_at=$2
WHERE id=$1;

-- name: GetNextFeedtoFetch :one
SELECT * FROM feeds
ORDER BY last_fetched ASC NULLS FIRST
LIMIT 1;