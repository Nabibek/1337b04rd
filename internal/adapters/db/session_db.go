package db

import (
	"1337b04rd/internal/core/repository"
	"log"
)

func (r *PostgresRepo) InsertSession(session repository.Session) {
	_, err := r.db.Exec(`
		INSERT INTO sessions (id, character_id, expires_at) 
		VALUES ($1, $2, $3)
		`, session.ID, session.CharacterID, session.ExpiresAt)
	if err != nil {
		log.Printf("Failed to save session: %v", err)
		return
	}
}

func (r *PostgresRepo) GetSession(sessionID string) (repository.Session, bool) {
	var session repository.Session
	session.ID = sessionID
	err := r.db.QueryRow(`
		SELECT character_id, expires_at 
		FROM sessions 
		WHERE id = $1
	`, sessionID).Scan(&session.CharacterID, &session.ExpiresAt)
	if err != nil {
		return session, false
	}
	return session, true
}
