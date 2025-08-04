package db_test

// import (
// 	"testing"
// 	"time"

// 	"1337b04rd/internal/adapters/db"
// 	"1337b04rd/internal/core/domain"

// 	_ "github.com/lib/pq"
// )

// func TestPostgresRepo_SessionMethods(t *testing.T) {
// 	dbConn := SetupTestDB(t)
// 	defer dbConn.Close()
// 	ClearTestData(t, dbConn)

// 	testRepo := db.NewPostgresRepo(dbConn)

// 	// Подготовка данных
// 	characterID := 42
// 	_, err := dbConn.Exec(`
// 		INSERT INTO characters (id, name,image_url) VALUES ($1, $2,$3)
// 	`, characterID, "Morty Smith", "http://example.com/rick.png")
// 	if err != nil {
// 		t.Fatalf("Failed to insert character: %v", err)
// 	}

// 	sessionID := "123e4567-e89b-12d3-a456-426614174000"
// 	expiresAt := time.Now().Add(24 * time.Hour)
// 	session := domain.Session{
// 		ID:          sessionID,
// 		CharacterID: characterID,
// 		ExpiresAt:   expiresAt,
// 	}

// 	// Тест InsertSession
// 	testRepo.InsertSession(session)

// 	// Тест GetSession
// 	gotSession, ok := testRepo.GetSession(sessionID)
// 	if !ok {
// 		t.Fatalf("Expected session to be found, but got not found")
// 	}

// 	if gotSession.ID != session.ID {
// 		t.Errorf("Expected ID %s, got %s", session.ID, gotSession.ID)
// 	}
// 	if gotSession.CharacterID != session.CharacterID {
// 		t.Errorf("Expected CharacterID %d, got %d", session.CharacterID, gotSession.CharacterID)
// 	}
// }
