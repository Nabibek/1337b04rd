DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS comments;

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE characters (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    image_url TEXT NOT NULL
);

CREATE TABLE sessions (
    id TEXT NOT NULL,
    character_id INTEGER REFERENCES characters(id),
    expires_at TIMESTAMP WITHOUT TIME ZONE
);

CREATE TABLE posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id INTEGER REFERENCES characters(id),
    name TEXT,
    title TEXT,
    content TEXT,
    image_url TEXT,
    last_commented_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_archived BOOLEAN DEFAULT FALSE
);

CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id UUID REFERENCES comments(id) ON DELETE CASCADE,
    post_id UUID NOT NULL REFERENCES posts(id),
    character_id INTEGER REFERENCES characters(id),
    name TEXT,
    content TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE user (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_name TEXT
)
CREATE INDEX idx_posts_created_at ON posts(created_at);
CREATE INDEX idx_posts_is_archived ON posts(is_archived);
CREATE INDEX idx_comments_post_id ON comments(post_id);