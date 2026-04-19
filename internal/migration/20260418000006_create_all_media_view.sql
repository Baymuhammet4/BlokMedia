-- +goose Up
CREATE OR REPLACE VIEW all_media AS
SELECT 
    video_id AS media_id,
    user_id,
    title,
    description,
    video_url AS media_url,
    'video' AS media_type,
    created_at
FROM videos
UNION ALL
SELECT 
    photo_id AS media_id,
    user_id,
    title,
    description,
    photo_url AS media_url,
    'photo' AS media_type,
    created_at
FROM photos
ORDER BY created_at DESC;

-- +goose Down
DROP VIEW IF EXISTS all_media;
