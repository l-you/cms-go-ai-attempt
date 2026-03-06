-- name: MicroPostsPublishByID
UPDATE micro_posts
SET _status = 'published'
WHERE id = ?;
