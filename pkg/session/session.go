package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"sync"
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

var (
	sessions = make(map[string]string)
	mu       sync.Mutex
)

func generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func setSession(w http.ResponseWriter, username string) {
	sessionID := generateSessionID()
	mu.Lock()
	sessions[sessionID] = username
	mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
	})
}

func getSession(r *http.Request) (string, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return "", false
	}
	mu.Lock()
	defer mu.Unlock()
	username, ok := sessions[cookie.Value]
	return username, ok
}

func RegSession(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username required", http.StatusBadRequest)
		return
	}
	setSession(w, username)
	fmt.Fprintf(w, "✅ Logged in as %s\n", username)
}

func CheckSession(w http.ResponseWriter, r *http.Request) {
	username, ok := getSession(r)
	if !ok {
		http.Error(w, "❌ Unauthorized", http.StatusUnauthorized)
		return
	}
	fmt.Fprintf(w, "🔐 Welcome back, %s!\n", username)
}