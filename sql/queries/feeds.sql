-- name: AddFeed :one
INSERT INTO feeds (id,name,url,created_at,updated_at,user_id)
VALUES($1,$2,$3,$4,$5,$6)

RETURNING *;


-- name: ResetFeed :exec
DELETE FROM feeds;


-- name: GetFeeds :many
SELECT feeds.name,feeds.url,users.name as user_name FROM feeds
INNER JOIN users ON feeds.user_id = users.id;



-- name: CreateFeedFollow :one
WITH feed_inserted AS(
    INSERT INTO feed_follows (id,user_id,feed_id,created_at,updated_at)
    VALUES($1,$2,$3,$4,$5)
    RETURNING *
)
SELECT feed_inserted.*, users.name as user_name , feeds.name as feed_name
from feed_inserted
INNER JOIN users on users.id = feed_inserted.user_id
INNER JOIN feeds On feeds.id = feed_inserted.feed_id;


-- name: GetFeedFollowsForUser :many
SELECT feed_follows.*,feeds.name as feed_name ,users.name as user_name FROM feed_follows
INNER JOIN users on feed_follows.user_id = users.id
INNER JOIN feeds on feed_follows.feed_id = feeds.id
WHERE feed_follows.user_id = $1;


-- name: GetFeedByURL :one
SELECT * FROM feeds
WHERE url = $1;