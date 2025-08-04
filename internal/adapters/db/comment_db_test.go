package db_test

// import (
// 	"database/sql"
// 	"os"
// 	"testing"

// 	"1337b04rd/internal/adapters/db"
// 	"1337b04rd/internal/core/domain"

// 	_ "github.com/lib/pq"
// )

// func SetupTestDB(t *testing.T) *sql.DB {
// 	t.Helper()

// 	host := os.Getenv("DB_HOST")
// 	if host == "" {
// 		host = "localhost"
// 	}
// 	port := os.Getenv("DB_PORT")
// 	if port == "" {
// 		port = "5432"
// 	}
// 	user := os.Getenv("DB_USER")
// 	if user == "" {
// 		user = "user"
// 	}
// 	password := os.Getenv("DB_PASSWORD")
// 	if password == "" {
// 		password = "1234"
// 	}
// 	dbname := os.Getenv("DB_NAME")
// 	if dbname == "" {
// 		dbname = "imageboard"
// 	}

// 	psqlInfo := "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + dbname + " sslmode=disable"

// 	dbConn, err := sql.Open("postgres", psqlInfo)
// 	if err != nil {
// 		t.Fatalf("Failed to open DB: %v", err)
// 	}
// 	if err := dbConn.Ping(); err != nil {
// 		t.Fatalf("Failed to ping DB: %v", err)
// 	}
// 	return dbConn
// }

// func ClearTestData(t *testing.T, db *sql.DB) {
// 	t.Helper()
// 	_, err := db.Exec("TRUNCATE comments, posts, characters RESTART IDENTITY CASCADE")
// 	if err != nil {
// 		t.Fatalf("Failed to clear test data: %v", err)
// 	}
// }

// func CreateTestPost(t *testing.T, db *sql.DB, postID string) {
// 	t.Helper()
// 	_, err := db.Exec(`
//         INSERT INTO posts (id, character_id, name, title, content, image_url) 
//         VALUES ($1, $2, $3, $4, $5, $6)`,
// 		postID, nil, "Test User", "Test Title", "Test Content", "https://example.com/image.jpg")
// 	if err != nil {
// 		t.Fatalf("Failed to insert test post: %v", err)
// 	}
// }

// func TestComment_db_AllMethods(t *testing.T) {
// 	dbConn := SetupTestDB(t)
// 	defer dbConn.Close()
// 	ClearTestData(t, dbConn)

// 	repo := db.NewPostgresRepo(dbConn)

// 	// Insert character
// 	character := domain.Character{
// 		ID:    1,
// 		Name:  "Rick Sanchez",
// 		Image: "https://example.com/rick.jpg",
// 	}
// 	repo.InsertCharacter(character)

// 	var charCount int
// 	err := dbConn.QueryRow("SELECT COUNT(*) FROM characters WHERE id = $1", character.ID).Scan(&charCount)
// 	if err != nil || charCount != 1 {
// 		t.Fatalf("Character insert failed or not found")
// 	}

// 	// Create post
// 	postID := "123e4567-e89b-12d3-a456-426614174000"

// 	CreateTestPost(t, dbConn, postID)

// 	// Add comment
// 	comment := domain.Comment{
// 		PostID:      postID,
// 		CharacterID: character.ID,
// 		Name:        "Morty",
// 		Content:     "Wubba lubba dub-dub!",
// 		ImageURL:    "https://example.com/comment.jpg",
// 	}
// 	err = repo.AddComment(comment)
// 	if err != nil {
// 		t.Fatalf("Failed to add comment: %v", err)
// 	}

// 	// Get comments for post
// 	postComments, err := repo.GetCommentsForPost(postID)
// 	if err != nil {
// 		t.Fatalf("GetCommentsForPost failed: %v", err)
// 	}
// 	if len(postComments) != 1 {
// 		t.Fatalf("Expected 1 comment for post, got %d", len(postComments))
// 	}

// 	// Check character join
// 	gotChar := postComments[0].Character
// 	if gotChar.Name != character.Name {
// 		t.Errorf("Expected character name %s, got %s", character.Name, gotChar.Name)
// 	}
// 	if gotChar.Image != character.Image {
// 		t.Errorf("Expected character image %s, got %s", character.Image, gotChar.Image)
// 	}

// 	// Check timestamps
// 	if postComments[0].CreatedAt.IsZero() {
// 		t.Error("Expected CreatedAt to be set")
// 	}
// }
