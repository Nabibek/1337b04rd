package domain

type User struct {
	SessionID string // from cookie
	Name      string // from Rick & Morty
	AvatarURL string // image URL from Rick & Morty
}

type UserRepository interface {
	GetOrCreate(sessionID string) (*User, error)
	UpdateName(sessionID, name string) error
}