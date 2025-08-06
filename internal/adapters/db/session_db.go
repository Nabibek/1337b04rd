package db

import (
	"database/sql"
	"fmt"
	"log/slog"

	"1337b04rd/internal/core/domain"
)

func (r *PostgresRepo) InsertSession(session domain.Session) {
	msg := fmt.Sprintf("Attempting to insert session id = %s,character_id = %v, expires_at = %v", slog.String("id", session.ID), slog.Int("character_id", session.CharacterID), slog.Any("expires_at", session.ExpiresAt))
	r.logger.Info(msg)
	_, err := r.db.Exec(`
        INSERT INTO sessions (id, character_id, expires_at) 
        VALUES ($1, $2, $3)
    `, session.ID, session.CharacterID, session.ExpiresAt)
	if err != nil {
		msg = fmt.Sprintf("Failed to insert session id = %s, err= %v", slog.String("id", session.ID), slog.Any("err", err))
		r.logger.Error(msg)
		return
	}
	msg = fmt.Sprintf("Session inserted successfully session id = %s, character_id= %v", slog.String("id", session.ID), slog.Int("character_id", session.CharacterID))
	r.logger.Info(msg)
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
		// Логируем детальную ошибку
		if err == sql.ErrNoRows {
			msg := fmt.Sprintf("Session not found session id = %s", slog.String("id", sessionID))
			r.logger.Warn(msg)

		} else {
			msg := fmt.Sprintf("Failed to retrieve session id = %s, err = %v", slog.String("id", sessionID), slog.Any("err", err))
			r.logger.Warn(msg)
		}
		return session, false
	}

	msg := fmt.Sprintf("Session retrieved successfully session id = %s, character_id= %v", slog.String("id", sessionID), slog.Int("character_id", session.CharacterID))
	r.logger.Info(msg)
	return session, true
}
