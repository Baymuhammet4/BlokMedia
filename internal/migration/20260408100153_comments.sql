-- +goose Up
CREATE  TABLE IF NOT EXISTS comments(
    "comment_id" SERIAL PRIMARY KEY,
    "user_id" UUID REFERENCES users(user_id) ON DELETE CASCADE,
    "video_id" UUID REFERENCES videos(video_id) ON DELETE CASCADE,
    "photo_id" UUID REFERENCES photos(photo_id) ON DELETE CASCADE,
    "content" VARCHAR(255) NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS comments;