package repository

import (
	"time"
)

type Post struct {
	ID          string
	CharacterID int
	Name        string
	Title       string
	Content     string
	ImageURL    string
	CreatedAt   time.Time
	IsArchived  bool
}
