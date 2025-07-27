package db_test

import (
	"log"
	"testing"
	"time"

	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/core/domain"

	_ "github.com/lib/pq"
)

func TestPost_db_AllMethods(t *testing.T) {
	test_db := SetupTestDB(t)
	defer test_db.Close()

	ClearTestData(t, test_db)
	repo := db.NewPostgresRepo(test_db)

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

	if err != nil {
		t.Fatalf("Failed to insert character: %v", err)
	}

	// 2. Создаем тестовый пост
	testPost := domain.Post{
		CharacterID:     characterID,
		Title:           "Test Title",
		Content:         "Test Content",
		ImageURL:        "https://example.com/image.png",
		LastCommentedAt: ptrTime(time.Now()),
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

	// 5. ArchivePosts
	err = repo.ArchivePosts(15 * time.Second)
	if err != nil {
		t.Errorf("ArchivePosts failed: %v", err)
	}

	// 6. GetArchivedPostByID
	archived, err := repo.GetArchivedPostByID(postID)
	if err != nil {
		t.Errorf("GetArchivedPostByID failed: %v", err)
	}
	if archived.ID != postID {
		t.Errorf("Expected post ID %v, got %v", postID, archived.ID)
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
