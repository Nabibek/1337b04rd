package repository

import "time"

type Comment struct {
	ID          string
	PostID      string
	CharacterID int
	Name        string
	Content     string
	ImageURL    string
	CreatedAt   time.Time
}
