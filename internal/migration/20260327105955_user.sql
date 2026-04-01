-- +goose Up
CREATE  TABLE IF NOT EXISTS users(
    "user_id" UUID UNIQUE DEFAULT gen_random_uuid(),
    "user_photo" VARCHAR(255), 
    "username" VARCHAR(255) UNIQUE NOT NULL,
    "email" VARCHAR(255) UNIQUE NOT NULL,
    "password" VARCHAR(255) NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS users;