package session

import (
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/core/repository"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"
)


func generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func SetSession(w http.ResponseWriter, id int) {
	var session repository.Session
	session.ID = generateSessionID()
	session.CharacterID = id
	session.ExpiresAt = time.Now().Add(7 * 24 * time.Hour)
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Path:     "/",
		Expires: session.ExpiresAt,
		HttpOnly: true,
	})
	db.InsertSession(session)
}

func GetSession(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}
	session, ok := db.GetSession(cookie.Value)
	return session.CharacterID, ok
}
