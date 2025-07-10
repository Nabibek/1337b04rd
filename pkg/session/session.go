package session

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

type Session struct {
	ID          string
	CharacterID string
	ExpiresAt   time.Time
}

var (
	sessions = make(map[string]int)
	mu       sync.Mutex
)

func generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func SetSession(w http.ResponseWriter, id int) {
	sessionID := generateSessionID()
	mu.Lock()
	sessions[sessionID] = id
	mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires: time.Now().Add(7 * 24 * time.Hour),
		HttpOnly: true,
	})
}

func GetSession(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}
	mu.Lock()
	defer mu.Unlock()
	username, ok := sessions[cookie.Value]
	return username, ok
}
