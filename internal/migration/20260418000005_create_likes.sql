-- +goose Up
CREATE TABLE IF NOT EXISTS likes (
    like_id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    video_id UUID REFERENCES videos(video_id) ON DELETE CASCADE,
    photo_id UUID REFERENCES photos(photo_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CHECK (video_id IS NOT NULL OR photo_id IS NOT NULL),
    UNIQUE(user_id, video_id),
    UNIQUE(user_id, photo_id)
);

-- +goose Down
DROP TABLE IF EXISTS likes;
