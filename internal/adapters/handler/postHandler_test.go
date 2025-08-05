package handler

// import (
// 	"bytes"
// 	"io"
// 	"mime/multipart"
// 	"net/http"
// 	"net/http/httptest"
// 	"strings"
// 	"testing"
// 	"time"

// 	"1337b04rd/internal/core/domain"
// 	"1337b04rd/internal/core/ports"
// )

// // mockPostService реализует интерфейс ports.PostService
// type mockPostService struct {
// 	received domain.Post
// 	err      error
// }

// type logging struct {
// 	logger ports.Logger
// }

// func (m *mockPostService) CreatePost(post domain.Post) error {
// 	m.received = post
// 	return m.err
// }

// func (m *mockPostService) GetArchivedPostByID(id string) (domain.Post, error) {
// 	return domain.Post{ID: id, Title: "Archived Title"}, nil
// }

// func (m *mockPostService) GetCommentsForPost(id string) ([]*domain.Comment, error) {
// 	return []*domain.Comment{
// 		{ID: "1", PostID: id},
// 	}, nil
// }

// func (m *mockPostService) GetPostByID(id string) (domain.Post, error) {
// 	return domain.Post{ID: "1", Title: "Test Title"}, nil
// }

// func (m *mockPostService) AddComment(w http.ResponseWriter, r *http.Request, comment domain.Comment) error {
// 	return nil
// }

// func (m *mockPostService) GetRecentPosts(limit int) ([]domain.Post, error) {
// 	return []domain.Post{
// 		{ID: "1", Title: "Test Post", Content: "This is a test post"},
// 	}, nil
// }

// func (m *mockPostService) ArchiveOldPosts(minutes int) error {
// 	return nil
// }

// func (m *mockPostService) ArchivePosts(expireInMinutes time.Duration) error {
// 	return nil
// }

// func (m *mockPostService) GetArchivedPosts() ([]domain.Post, error) {
// 	return []domain.Post{
// 		{ID: "2", Title: "Archived Post", Content: "This is archived"},
// 	}, nil
// }

// func TestCreatePost(t *testing.T) {
// 	var buf bytes.Buffer
// 	writer := multipart.NewWriter(&buf)

// 	// Добавим обычные поля
// 	_ = writer.WriteField("name", "TestUser")
// 	_ = writer.WriteField("subject", "TestTitle")
// 	_ = writer.WriteField("comment", "TestComment")

// 	// Добавим файл
// 	fileWriter, err := writer.CreateFormFile("file", "testfile.txt")
// 	if err != nil {
// 		t.Fatalf("Error creating form file: %v", err)
// 	}
// 	_, _ = io.Copy(fileWriter, strings.NewReader("This is test file content"))

// 	writer.Close()

// 	// Создаем мок и handler
// 	mockService := &mockPostService{}
// 	logger := &logging{}
// 	handlerInstance := NewPostHandler(mockService, logger)

// 	req := httptest.NewRequest(http.MethodPost, "/create", &buf)
// 	req.Header.Set("Content-Type", writer.FormDataContentType())

// 	rr := httptest.NewRecorder()

// 	// Вызов
// 	handlerInstance.CreatePost(rr, req)

// 	// Проверки
// 	if status := rr.Result().StatusCode; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}

// 	if mockService.received.Name != "TestUser" ||
// 		mockService.received.Title != "TestTitle" ||
// 		mockService.received.Content != "TestComment" {
// 		t.Errorf("handler did not pass correct data to service")
// 	}

// 	if mockService.received.FileName != "testfile.txt" {
// 		t.Errorf("expected file name 'testfile.txt', got '%s'", mockService.received.FileName)
// 	}

// 	if string(mockService.received.FileData) != "This is test file content" {
// 		t.Errorf("file content mismatch")
// 	}
// }
