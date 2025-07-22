package db

import (
	"1337b04rd/internal/core/domain"
	"log"
)

func (r *PostgresRepo) InsertSession(session domain.Session) {
	_, err := r.db.Exec(`
		INSERT INTO sessions (id, character_id, expires_at) 
		VALUES ($1, $2, $3)
		`, session.ID, session.CharacterID, session.ExpiresAt)
	if err != nil {
		log.Printf("Failed to save session: %v", err)
		return
	}
}

func (r *PostgresRepo) GetSession(sessionID string) (domain.Session, bool) {
	var session domain.Session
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
