package repository

import (
	"1337b04rd/internal/adapters/rickmorty"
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
	Character   rickmorty.Character
}
