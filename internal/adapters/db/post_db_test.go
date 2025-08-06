package db_test

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/core/domain"

	_ "github.com/lib/pq"
)

type MockLogger struct {
	InfoLogs  []string
	ErrorLogs []string
	WarnLogs  []string
}

// NewMockLogger создает новый экземпляр MockLogger
func NewMockLogger() *MockLogger {
	return &MockLogger{
		InfoLogs:  []string{},
		ErrorLogs: []string{},
		WarnLogs:  []string{},
	}
}

// Info реализует метод Info для MockLogger
func (m *MockLogger) Info(msg string) {
	m.InfoLogs = append(m.InfoLogs, msg)
}

// Error реализует метод Error для MockLogger
func (m *MockLogger) Error(msg string) {
	m.ErrorLogs = append(m.ErrorLogs, msg)
}

// Warn реализует метод Warn для MockLogger
func (m *MockLogger) Warn(msg string) {
	m.WarnLogs = append(m.WarnLogs, msg)
}

// GetAllLogs собирает все логи в одну строку для проверки
func (m *MockLogger) GetAllLogs() string {
	var sb strings.Builder
	for _, log := range m.InfoLogs {
		sb.WriteString(fmt.Sprintf("[INFO] %s\n", log))
	}
	for _, log := range m.WarnLogs {
		sb.WriteString(fmt.Sprintf("[WARN] %s\n", log))
	}
	for _, log := range m.ErrorLogs {
		sb.WriteString(fmt.Sprintf("[ERROR] %s\n", log))
	}
	return sb.String()
}

func TestPost_db_AllMethods(t *testing.T) {
	test_db := SetupTestDB(t)
	defer test_db.Close()
	logger := &MockLogger{}
	ClearTestData(t, test_db)
	repo := db.NewPostgresRepo(test_db, logger)

	// 1. Вставляем тестового персонажа
	characterID := 1 // или uuid.New() если UUID
	_, err := test_db.Exec(`
		INSERT INTO characters (id, name, image_url)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO NOTHING
	`, characterID, "Rick Sanchez", "http://example.com/rick.png")
	if err != nil {
		t.Fatalf("Failed to insert character: %v", err)
	}

	// 2. Создаем тестовый пост с временем, достаточным для архивации
	testPost := domain.Post{
		CharacterID:     characterID,
		Title:           "Test Title",
		Content:         "Test Content",
		ImageURL:        "https://example.com/image.png",
		LastCommentedAt: ptrTime(time.Now().Add(-20 * time.Second)), // Устанавливаем комментарий, чтобы пост был старым
	}

	// 3. InsertPost
	err = repo.InsertPost(testPost)
	if err != nil {
		t.Fatalf("InsertPost failed: %v", err)
	}
	var postID string

	err = test_db.QueryRow(`SELECT id FROM posts LIMIT 1`).Scan(&postID)
	if err != nil {
		log.Fatalf("Failed to get post ID: %v", err)
	}
	testPost.ID = postID

	// 4. GetPostByID
	gotPost, err := repo.GetPostByID(postID)
	if err != nil {
		t.Errorf("GetPostByID failed: %v", err)
	}
	if gotPost.ID != postID {
		t.Errorf("Expected ID %v, got %v", postID, gotPost.ID)
	}
	if gotPost.Character.Name != "Rick Sanchez" {
		t.Errorf("Expected character Rick Sanchez, got %v", gotPost.Character)
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
