package repository

import "time"

type Session struct {
	ID          string
	CharacterID int
	ExpiresAt   time.Time
}
