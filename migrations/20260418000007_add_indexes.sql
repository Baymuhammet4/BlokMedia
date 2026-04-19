-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_videos_user_id ON videos(user_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_videos_created_at ON videos(created_at DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_photos_user_id ON photos(user_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_photos_created_at ON photos(created_at DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_comments_video_id ON comments(video_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_comments_photo_id ON comments(photo_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_comments_user_id ON comments(user_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_comments_created_at ON comments(created_at DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_video_id ON likes(video_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_photo_id ON likes(photo_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_user_id ON likes(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_videos_user_id;
DROP INDEX IF EXISTS idx_videos_created_at;
DROP INDEX IF EXISTS idx_photos_user_id;
DROP INDEX IF EXISTS idx_photos_created_at;
DROP INDEX IF EXISTS idx_comments_video_id;
DROP INDEX IF EXISTS idx_comments_photo_id;
DROP INDEX IF EXISTS idx_comments_user_id;
DROP INDEX IF EXISTS idx_comments_created_at;
DROP INDEX IF EXISTS idx_likes_video_id;
DROP INDEX IF EXISTS idx_likes_photo_id;
DROP INDEX IF EXISTS idx_likes_user_id;
