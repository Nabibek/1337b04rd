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


func HomeHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil || cookie.Value == "" {
		sessionID := uuid.New().String()

		http.SetCookie(w, &http.Cookie{
			Name:  "session_id",
			Value: sessionID,
			Path: "/",
			HttpOnly: true,
		})

		fmt.Fprintf(w, "🆕 New session created: %s\n", sessionID)
		return
	}
	fmt.Fprintf(w, "🔁 Existing session: %s\n", cookie.Value)
}

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil || cookie.Value == "" {
		http.Error(w, "Unauthorized - no session", http.StatusUnauthorized)
		return
	}

	fmt.Fprintf(w, "🔐 Welcome back, your session is %s\n", cookie.Value)
}