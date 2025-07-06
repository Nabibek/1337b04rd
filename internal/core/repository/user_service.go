package repository

import "time"

type User struct {
	SessionID string    `json:"session_id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}
