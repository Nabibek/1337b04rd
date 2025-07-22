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
	ID          string
	CharacterID int
	Name        string
	Title       string
	Content     string
	ImageURL    string
	FileName    string
	FileData    []byte
	Request     *http.Request
	Response    http.ResponseWriter
	CreatedAt   time.Time
	IsArchived  bool
	Character   Character
}

type Comment struct {
	ID          string
	PostID      string
	CharacterID int
	Name        string
	Content     string
	ImageURL    string
	FileBytes   []byte
	FileName    string
	CreatedAt   time.Time
	Character   Character
}

type Session struct {
	ID          string
	CharacterID int
	ExpiresAt   time.Time
}
