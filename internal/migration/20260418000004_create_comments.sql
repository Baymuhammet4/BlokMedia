-- +goose Up
CREATE TABLE IF NOT EXISTS comments (
    comment_id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    video_id UUID REFERENCES videos(video_id) ON DELETE CASCADE,
    photo_id UUID REFERENCES photos(photo_id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CHECK (video_id IS NOT NULL OR photo_id IS NOT NULL)
);

-- +goose Down
DROP TABLE IF EXISTS comments;
