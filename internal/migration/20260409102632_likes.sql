-- +goose Up
CREATE TABLE IF NOT EXISTS likes(
    "like_id" SERIAL PRIMARY KEY,
    "user_id" UUID REFERENCES users(user_id) ON DELETE CASCADE,
    "video_id" UUID REFERENCES videos(video_id) ON DELETE CASCADE,
    "photo_id" UUID REFERENCES photos(photo_id) ON DELETE CASCADE,
    "created_at" TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX ON likes(user_id, video_id) WHERE video_id IS NOT NULL;
CREATE UNIQUE INDEX ON likes(user_id, photo_id) WHERE photo_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS likes;