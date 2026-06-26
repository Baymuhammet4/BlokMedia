-- +goose Up
ALTER TABLE likes ADD CONSTRAINT unique_user_video_like UNIQUE NULLS NOT DISTINCT (user_id, video_id);

-- +goose Down
ALTER TABLE likes DROP CONSTRAINT unique_user_video_like;
