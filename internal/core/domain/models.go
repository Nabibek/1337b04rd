package domain

import (
	"time"
)

type Post struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	ImageURL  string    `json:"image_url"`
	User      User      `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	Comments  []Comment `json:"comments"`
	IsDeleted bool      `json:"is_deleted"`
	ViewCount int       `json:"view_count"`
}

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	ParentID  string    `json:"parent_id"`
	Content   string    `json:"content"`
	User      User      `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	IsDeleted bool      `json:"is_deleted"`
}

type User struct {
	SessionID string    `json:"session_id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}

type Character struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

type Archiver struct {
	postRepo PostRepository
	interval time.Duration
}

type BoardService struct {
	postRepo     PostRepository
	userRepo     UserRepository
	avatarClient AvatarClient
	imageStorage ImageStorage
}