CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Search comment content
CREATE INDEX IF NOT EXISTS idx_comments_content
ON comments USING GIN (content gin_trgm_ops);

-- Search post titles
CREATE INDEX IF NOT EXISTS idx_posts_title
ON posts USING GIN (title gin_trgm_ops);

-- Filter posts by tags
CREATE INDEX IF NOT EXISTS idx_posts_tags
ON posts USING GIN (tags);

-- Retrieve posts belonging to a user
CREATE INDEX IF NOT EXISTS idx_posts_user_id
ON posts (user_id);

-- Retrieve comments belonging to a post
CREATE INDEX IF NOT EXISTS idx_comments_post_id
ON comments (post_id);

-- Retrieve users followed by a particular user
CREATE INDEX IF NOT EXISTS idx_followers_follower_id
ON followers (follower_id);