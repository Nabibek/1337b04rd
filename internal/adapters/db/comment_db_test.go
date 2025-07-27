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

func setupTestDB() (*sql.DB, error) {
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

func clearTestData(db *sql.DB) {
	db.Exec("TRUNCATE TABLE comments, posts, characters RESTART IDENTITY CASCADE")
}

func createTestPost(db *sql.DB, postID string) error {
	_, err := db.Exec(`
        INSERT INTO posts (id, character_id, name, title, content, image_url) 
        VALUES ($1, $2, $3, $4, $5, $6)`,
		postID, nil, "Test User", "Test Title", "Test Content", "https://example.com/image.jpg")
	return err
}

func TestInsertCharacter(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}

	// Тест успешной вставки персонажа
	repo.InsertCharacter(character)

	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM characters WHERE id = $1", character.ID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query character count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 character, got %d", count)
	}

	// Проверка полей вставленного персонажа
	var name, imageURL string
	err = dbConn.QueryRow("SELECT name, image_url FROM characters WHERE id = $1", character.ID).Scan(&name, &imageURL)
	if err != nil {
		t.Errorf("Failed to query character data: %v", err)
	}
	if name != character.Name {
		t.Errorf("Expected name %s, got %s", character.Name, name)
	}
	if imageURL != character.Image {
		t.Errorf("Expected image %s, got %s", character.Image, imageURL)
	}
}

func TestAddComment_WithValidCharacter(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Создаем тестовый пост
	postID := "123e4567-e89b-12d3-a456-426614174000"
	err = createTestPost(dbConn, postID)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Создаем персонажа
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	comment := domain.Comment{
		PostID:      postID,
		CharacterID: 1,
		Name:        "Test User",
		Content:     "This is a test comment",
		ImageURL:    "https://example.com/comment.jpg",
	}

	// Тест успешного добавления комментария
	err = repo.AddComment(comment)
	if err != nil {
		t.Errorf("Failed to add comment: %v", err)
	}

	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = $1", comment.PostID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query comment count: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 comment, got %d", count)
	}

	// Проверка полей вставленного комментария
	var (
		dbPostID, dbCharacterID, dbName, dbContent, dbImageURL sql.NullString
		createdAt                                              time.Time
		dbID                                                   string
	)
	err = dbConn.QueryRow(`
        SELECT id, post_id, character_id, name, content, image_url, created_at 
        FROM comments WHERE post_id = $1`, comment.PostID).Scan(
		&dbID, &dbPostID, &dbCharacterID, &dbName, &dbContent, &dbImageURL, &createdAt)
	if err != nil {
		t.Errorf("Failed to query comment data: %v", err)
	}
	if dbPostID.String != comment.PostID {
		t.Errorf("Expected post_id %s, got %s", comment.PostID, dbPostID.String)
	}
	if dbCharacterID.Valid && dbCharacterID.String != "1" {
		t.Errorf("Expected character_id 1, got %s", dbCharacterID.String)
	}
	if dbName.Valid && dbName.String != comment.Name {
		t.Errorf("Expected name %s, got %s", comment.Name, dbName.String)
	}
	if dbContent.String != comment.Content {
		t.Errorf("Expected content %s, got %s", comment.Content, dbContent.String)
	}
	if dbImageURL.Valid && dbImageURL.String != comment.ImageURL {
		t.Errorf("Expected image_url %s, got %s", comment.ImageURL, dbImageURL.String)
	}
	// Проверяем, что время создано (не нулевое)
	if createdAt.IsZero() {
		t.Error("Expected created_at to be set")
	}
}

func TestGetComments_Empty(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Тест получения комментариев из пустой таблицы
	comments, err := repo.GetComments()
	if err != nil {
		t.Errorf("Failed to get comments: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("Expected 0 comments, got %d", len(comments))
	}
}

func TestGetCommentsForPost_WithValidPost(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Подготавливаем тестовые данные
	character := domain.Character{
		ID:    1,
		Name:  "Rick Sanchez",
		Image: "https://example.com/rick.jpg",
	}
	repo.InsertCharacter(character)

	// Создаем тестовый пост
	postID := "123e4567-e89b-12d3-a456-426614174003"
	err = createTestPost(dbConn, postID)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	comment := domain.Comment{
		PostID:      postID,
		CharacterID: 1,
		Name:        "User1",
		Content:     "Test comment",
		ImageURL:    "https://example.com/comment.jpg",
	}
	err = repo.AddComment(comment)
	if err != nil {
		t.Errorf("Failed to add test comment: %v", err)
	}

	// Получаем комментарии для конкретного поста
	comments, err := repo.GetCommentsForPost(postID)
	if err != nil {
		t.Errorf("Failed to get comments for post: %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("Expected 1 comment, got %d", len(comments))
	}

	// Проверяем данные комментария
	if len(comments) > 0 {
		resultComment := comments[0]
		if resultComment.PostID != postID {
			t.Errorf("Expected post_id %s, got %s", postID, resultComment.PostID)
		}
		if resultComment.Name != "User1" {
			t.Errorf("Expected name User1, got %s", resultComment.Name)
		}
		if resultComment.Content != "Test comment" {
			t.Errorf("Expected content 'Test comment', got %s", resultComment.Content)
		}

		// Проверяем, что персонаж был правильно связан
		if resultComment.Character.ID != 1 {
			t.Errorf("Expected character ID 1, got %d", resultComment.Character.ID)
		}
		if resultComment.Character.Name != "Rick Sanchez" {
			t.Errorf("Expected character name 'Rick Sanchez', got %s", resultComment.Character.Name)
		}
	}
}

func TestGetCommentsForPost_WithCharacterJoin(t *testing.T) {
	dbConn, err := setupTestDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewPostgresRepo(dbConn)
	clearTestData(dbConn)

	// Подготавливаем тестовые данные с персонажем
	character := domain.Character{
		ID:    1,
		Name:  "Morty Smith",
		Image: "https://example.com/morty.jpg",
	}
	repo.InsertCharacter(character)

	// Создаем тестовый пост
	postID := "123e4567-e89b-12d3-a456-426614174004"
	err = createTestPost(dbConn, postID)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	comment := domain.Comment{
		PostID:      postID,
		CharacterID: 1,
		Name:        "User1",
		Content:     "Comment with character",
		ImageURL:    "https://example.com/comment.jpg",
	}
	err = repo.AddComment(comment)
	if err != nil {
		t.Errorf("Failed to add test comment: %v", err)
	}

	// Получаем комментарии для поста
	comments, err := repo.GetCommentsForPost(postID)
	if err != nil {
		t.Errorf("Failed to get comments for post: %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("Expected 1 comment, got %d", len(comments))
	}

	// Проверяем, что персонаж правильно присоединился
	if len(comments) > 0 {
		resultComment := comments[0]
		if resultComment.Character.ID == 0 {
			t.Error("Expected character to be joined, but got empty character")
		}
		if resultComment.Character.Name != "Morty Smith" {
			t.Errorf("Expected character name 'Morty Smith', got %s", resultComment.Character.Name)
		}
		if resultComment.Character.Image != "https://example.com/morty.jpg" {
			t.Errorf("Expected character image URL, got %s", resultComment.Character.Image)
		}
	}
}
