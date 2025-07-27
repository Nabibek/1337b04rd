package db_test

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/core/domain"

	_ "github.com/lib/pq"
)

func setupTestDBForSessions() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "user"
	}
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "1234"
	}
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "imageboard"
	}

	psqlInfo := "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + dbname + " sslmode=disable"

	dbConn, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	err = dbConn.Ping()
	if err != nil {
		return nil, err
	}

	return dbConn, nil
}

func clearTestDataForSessions(db *sql.DB) {
	db.Exec("TRUNCATE TABLE sessions, characters RESTART IDENTITY CASCADE")
}

func TestInsertSession_Success(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	// Создаем персонажа для внешнего ключа
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	session := domain.Session{
		ID:          "test-session-id-123",
		CharacterID: 1,
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	// Тест успешной вставки сессии
	repo.InsertSession(session)

	// Проверяем, что сессия была вставлена
	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM sessions WHERE id = $1", session.ID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query session count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 session, got %d", count)
	}

	// Проверяем поля вставленной сессии
	var (
		dbCharacterID int
		dbExpiresAt   time.Time
	)
	err = dbConn.QueryRow("SELECT character_id, expires_at FROM sessions WHERE id = $1", session.ID).Scan(&dbCharacterID, &dbExpiresAt)
	if err != nil {
		t.Errorf("Failed to query session data: %v", err)
	}
	if dbCharacterID != session.CharacterID {
		t.Errorf("Expected character_id %d, got %d", session.CharacterID, dbCharacterID)
	}
	if !dbExpiresAt.Equal(session.ExpiresAt) && !dbExpiresAt.Truncate(time.Second).Equal(session.ExpiresAt.Truncate(time.Second)) {
		t.Errorf("Expected expires_at %v, got %v", session.ExpiresAt, dbExpiresAt)
	}
}

func TestInsertSession_WithoutCharacter(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	session := domain.Session{
		ID:          "test-session-id-456",
		CharacterID: 0, // 0 означает NULL в данном контексте
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	// Тест вставки сессии без персонажа
	repo.InsertSession(session)

	// Проверяем, что сессия была вставлена
	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM sessions WHERE id = $1", session.ID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query session count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 session, got %d", count)
	}
}

func TestGetSession_ExistingSession(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	// Создаем персонажа
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	// Подготавливаем тестовую сессию
	sessionID := "test-session-id-789"
	expiresAt := time.Now().Add(1 * time.Hour)

	_, err = dbConn.Exec(`
        INSERT INTO sessions (id, character_id, expires_at) 
        VALUES ($1, $2, $3)
    `, sessionID, 1, expiresAt)
	if err != nil {
		t.Fatalf("Failed to insert test session: %v", err)
	}

	// Получаем сессию
	session, exists := repo.GetSession(sessionID)
	if !exists {
		t.Error("Expected session to exist, but it doesn't")
	}
	if session.ID != sessionID {
		t.Errorf("Expected session ID %s, got %s", sessionID, session.ID)
	}
	if session.CharacterID != 1 {
		t.Errorf("Expected character_id 1, got %d", session.CharacterID)
	}
	// Сравниваем время с точностью до секунды из-за возможных различий в наносекундах
	if !session.ExpiresAt.Truncate(time.Second).Equal(expiresAt.Truncate(time.Second)) {
		t.Errorf("Expected expires_at %v, got %v", expiresAt, session.ExpiresAt)
	}
}

func TestGetSession_ExistingSessionWithoutCharacter(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	// Подготавливаем тестовую сессию без персонажа
	sessionID := "test-session-id-999"
	expiresAt := time.Now().Add(1 * time.Hour)

	_, err = dbConn.Exec(`
        INSERT INTO sessions (id, character_id, expires_at) 
        VALUES ($1, $2, $3)
    `, sessionID, nil, expiresAt)
	if err != nil {
		t.Fatalf("Failed to insert test session: %v", err)
	}

	// Получаем сессию
	session, exists := repo.GetSession(sessionID)
	if !exists {
		t.Error("Expected session to exist, but it doesn't")
	}
	if session.ID != sessionID {
		t.Errorf("Expected session ID %s, got %s", sessionID, session.ID)
	}
	if session.CharacterID != 0 {
		t.Errorf("Expected character_id 0, got %d", session.CharacterID)
	}
}

func TestGetSession_NonExistentSession(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	// Тест получения несуществующей сессии
	session, exists := repo.GetSession("non-existent-session-id")
	if exists {
		t.Error("Expected session not to exist, but it does")
	}
	// Проверяем, что ID все равно устанавливается
	if session.ID != "non-existent-session-id" {
		t.Errorf("Expected session ID to be set, got %s", session.ID)
	}
}

func TestGetSession_EmptySessionID(t *testing.T) {
	dbConn, err := setupTestDBForSessions()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestDataForSessions(dbConn)

	// Тест получения сессии с пустым ID
	session, exists := repo.GetSession("")
	if exists {
		t.Error("Expected session not to exist with empty ID, but it does")
	}
	if session.ID != "" {
		t.Errorf("Expected empty session ID, got %s", session.ID)
	}
}
