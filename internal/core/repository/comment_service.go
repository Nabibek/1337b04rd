package repository

import (
	"1337b04rd/internal/adapters/rickmorty"
	"time"
)

type Comment struct {
	ID          string
	PostID      string
	CharacterID int
	Name        string
	Content     string
	ImageURL    string
	CreatedAt   time.Time
	Character   rickmorty.Character
}
