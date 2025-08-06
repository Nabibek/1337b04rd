package domain

import (
	"net/http"
	"time"
)

type Character struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type Post struct {
	ID              string
	CharacterID     int
	Name            string
	Title           string
	Content         string
	ImageURL        string
	FileName        string
	FileData        []byte
	Request         *http.Request
	Response        http.ResponseWriter
	LastCommentedAt *time.Time
	CreatedAt       time.Time
	IsArchived      bool
	Character       Character
}

type Comment struct {
	ID          string
	PostID      string
	ParentID    *string
	CharacterID int
	Name        string
	Content     string
	ImageURL    string
	FileBytes   []byte
	FileName    string
	Depth       int
	CreatedAt   time.Time
	Character   Character
	Replies     []*Comment
}

type Session struct {
	ID          string
	CharacterID int
	ExpiresAt   time.Time
}
