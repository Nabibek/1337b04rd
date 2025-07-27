package db_test

import (
	"testing"

	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/core/domain"

	_ "github.com/lib/pq"
)

func TestInsertPost_Success(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	post := domain.Post{
		CharacterID: 0,
		Name:        "Test User",
		Title:       "Test Title",
		Content:     "Test Content",
		ImageURL:    "https://example.com/image.jpg",
		IsArchived:  false,
	}

	// Тест успешной вставки поста
	err = repo.InsertPost(post)
	if err != nil {
		t.Errorf("Failed to insert post: %v", err)
	}

	// Проверяем, что пост был вставлен
	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count)
	if err != nil {
		t.Errorf("Failed to query post count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 post, got %d", count)
	}
}

func TestInsertPost_WithCharacter(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Создаем персонажа
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	post := domain.Post{
		CharacterID: 1,
		Name:        "Test User",
		Title:       "Test Title with Character",
		Content:     "Test Content",
		ImageURL:    "https://example.com/image.jpg",
		IsArchived:  false,
	}

	// Тест успешной вставки поста с персонажем
	err = repo.InsertPost(post)
	if err != nil {
		t.Errorf("Failed to insert post with character: %v", err)
	}

	// Проверяем, что пост был вставлен
	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM posts WHERE character_id = 1").Scan(&count)
	if err != nil {
		t.Errorf("Failed to query post count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 post with character, got %d", count)
	}
}

func TestGetPostByID_WithCharacter(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Создаем персонажа
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	// Создаем тестовый пост с персонажем
	post := domain.Post{
		CharacterID: 1,
		Name:        "Test User",
		Title:       "Test Title with Character",
		Content:     "Test Content",
		ImageURL:    "https://example.com/image.jpg",
		IsArchived:  false,
	}
	err = repo.InsertPost(post)
	if err != nil {
		t.Fatalf("Failed to insert test post: %v", err)
	}

	// Получаем ID вставленного поста
	var postID string
	err = dbConn.QueryRow("SELECT id FROM posts LIMIT 1").Scan(&postID)
	if err != nil {
		t.Fatalf("Failed to get post ID: %v", err)
	}

	// Получаем пост по ID
	resultPost, err := repo.GetPostByID(postID)
	if err != nil {
		t.Errorf("Failed to get post by ID: %v", err)
	}
	if resultPost.Character.ID != 1 {
		t.Errorf("Expected character ID 1, got %d", resultPost.Character.ID)
	}
	if resultPost.Character.Name != "Rick Sanchez" {
		t.Errorf("Expected character name 'Rick Sanchez', got %s", resultPost.Character.Name)
	}
}

func TestGetPostByID_NonExistent(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Тест получения несуществующего поста
	_, err = repo.GetPostByID("non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent post, got nil")
	}
}

func TestGetArchivedPosts_Empty(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Тест получения архивных постов из пустой таблицы
	posts, err := repo.GetArchivedPosts()
	if err != nil {
		t.Errorf("Failed to get archived posts: %v", err)
	}
	if len(posts) != 0 {
		t.Errorf("Expected 0 archived posts, got %d", len(posts))
	}
}

func TestGetArchivedPostByID_NonExistent(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Тест получения несуществующего архивного поста
	_, err = repo.GetArchivedPostByID("non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent archived post, got nil")
	}
}
