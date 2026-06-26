-- +goose Up
CREATE TABLE IF NOT EXISTS messages(
    "message_id" SERIAL PRIMARY KEY,
    "sender_id" UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    "receiver_id" UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    "content" TEXT NOT NULL,
    "is_read" BOOLEAN DEFAULT FALSE,
    "created_at" TIMESTAMPTZ DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS messages;