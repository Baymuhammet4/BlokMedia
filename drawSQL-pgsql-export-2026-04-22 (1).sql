-- Ulanyjylar tablisasy
CREATE TABLE users (
    user_id UUID PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    user_photo TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Videolar tablisasy
CREATE TABLE videos (
    video_id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    video_url TEXT NOT NULL,
    thumbnail_url TEXT,
    likes_count INT DEFAULT 0,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Suratlar tablisasy
CREATE TABLE photos (
    photo_id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id),
    title VARCHAR(255),
    description TEXT,
    photo_url TEXT NOT NULL,
    likes_count INT DEFAULT 0,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Teswirler tablisasy
CREATE TABLE comments (
    comment_id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id),
    video_id UUID REFERENCES videos(video_id),
    photo_id UUID REFERENCES photos(photo_id),
    content TEXT NOT NULL,
    created_at TIMESTAMP
);

-- Halanmalar tablisasy
CREATE TABLE likes (
    like_id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id),
    video_id UUID REFERENCES videos(video_id),
    photo_id UUID REFERENCES photos(photo_id),
    created_at TIMESTAMP
);

-- Habarlar tablisasy (TÄZE)
CREATE TABLE messages (
    message_id SERIAL PRIMARY KEY,
    sender_id UUID NOT NULL REFERENCES users(user_id),
    receiver_id UUID NOT NULL REFERENCES users(user_id),
    content TEXT NOT NULL,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT now()
);

-- Ähli media tablisasy (TÄZE)
CREATE TABLE all_media (
    media_id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(user_id),
    title VARCHAR(255),
    description TEXT,
    media_url TEXT NOT NULL,
    media_type VARCHAR(10) NOT NULL CHECK (media_type IN ('video', 'photo')),
    created_at TIMESTAMP DEFAULT now()
);

-- Täze video goşulanda all_media-e awtomatik ýazgy goşýan trigger (TÄZE)
CREATE OR REPLACE FUNCTION insert_all_media_from_video()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO all_media (media_id, user_id, title, description, media_url, media_type, created_at)
    VALUES (NEW.video_id, NEW.user_id, NEW.title, NEW.description, NEW.video_url, 'video', NEW.created_at);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_video_to_all_media
AFTER INSERT ON videos
FOR EACH ROW EXECUTE FUNCTION insert_all_media_from_video();

-- Täze surat goşulanda all_media-e awtomatik ýazgy goşýan trigger (TÄZE)
CREATE OR REPLACE FUNCTION insert_all_media_from_photo()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO all_media (media_id, user_id, title, description, media_url, media_type, created_at)
    VALUES (NEW.photo_id, NEW.user_id, NEW.title, NEW.description, NEW.photo_url, 'photo', NEW.created_at);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_photo_to_all_media
AFTER INSERT ON photos
FOR EACH ROW EXECUTE FUNCTION insert_all_media_from_photo();
