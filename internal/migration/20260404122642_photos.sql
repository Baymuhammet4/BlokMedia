-- +goose Up
CREATE TABLE IF NOT EXISTS photos(
    "photo_id" UUID UNIQUE DEFAULT gen_random_uuid(),
    "user_id"  UUID NOT NULL REFERENCES users(user_id),
    "title" VARCHAR(255) NOT NULL,
    "description" VARCHAR(255) NOT NULL,
    "photo_url" VARCHAR(255) UNIQUE NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS photos;
