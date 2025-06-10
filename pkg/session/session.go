package session

import (
	"net/http"
	"time"
)

type Session struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"` // References User.SessionID
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	LastActive time.Time `json:"last_active"`
	IPAddress  string    `json:"ip_address"` // For security
	UserAgent  string    `json:"user_agent"` // For analytics
}

type SessionCookie struct {
	Name     string
	Value    string
	Path     string
	Domain   string
	Expires  time.Time
	Secure   bool
	HttpOnly bool
	SameSite http.SameSite
}
