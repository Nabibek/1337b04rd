package db

import (
	"database/sql"
	"log/slog"

	"1337b04rd/internal/core/domain"
)

func (r *PostgresRepo) InsertSession(session domain.Session) {
	slog.Info("Attempting to insert session", slog.String("id", session.ID), slog.Int("character_id", session.CharacterID), slog.Any("expires_at", session.ExpiresAt))

	_, err := r.db.Exec(`
        INSERT INTO sessions (id, character_id, expires_at) 
        VALUES ($1, $2, $3)
    `, session.ID, session.CharacterID, session.ExpiresAt)
	if err != nil {
		slog.Error("Failed to insert session", slog.String("id", session.ID), slog.Any("err", err))
		return
	}
	slog.Info("Session inserted successfully", slog.String("id", session.ID), slog.Int("character_id", session.CharacterID))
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
			slog.Warn("Session not found", slog.String("id", sessionID))
		} else {
			slog.Warn("Failed to retrieve session", slog.String("id", sessionID), slog.Any("err", err))
		}
		return session, false
	}

	slog.Info("Session retrieved successfully", slog.String("id", sessionID), slog.Int("character_id", session.CharacterID))
	return session, true
}
