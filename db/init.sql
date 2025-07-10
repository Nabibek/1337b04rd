DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS comments;
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
-- Posts table
CREATE TABLE posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT,
    title TEXT,
    content TEXT,
    image_url TEXT,
    user_session_id TEXT,
    user_name TEXT,
    user_avatar_url TEXT,
    created_at TIMESTAMP,
    is_archived BOOLEAN DEFAULT FALSE
);

-- Comments table
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES posts(id),
    parent_id TEXT,
    content TEXT NOT NULL,
    user_session_id TEXT NOT NULL,
    user_name TEXT NOT NULL,
    user_avatar_url TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
);

-- Users table (for name changes)
CREATE TABLE users (
    session_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    avatar_url TEXT NOT NULL
);

-- Indexes for performance
CREATE INDEX idx_posts_created_at ON posts(created_at);
CREATE INDEX idx_posts_is_archived ON posts(is_archived);
CREATE INDEX idx_comments_post_id ON comments(post_id);