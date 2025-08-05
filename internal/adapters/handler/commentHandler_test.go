package handler

// import (
// 	"bytes"
// 	"io"
// 	"mime/multipart"
// 	"net/http"
// 	"net/http/httptest"
// 	"strings"
// 	"testing"
// )

// func createCommentForm(t *testing.T, postID, name, content string, fileContent []byte, fileName string) (*bytes.Buffer, string) {
// 	body := &bytes.Buffer{}
// 	writer := multipart.NewWriter(body)

// 	// Добавляем текстовые поля
// 	_ = writer.WriteField("postid", postID)
// 	_ = writer.WriteField("name", name)
// 	_ = writer.WriteField("content", content)

// 	// Добавляем файл, если он есть
// 	if fileContent != nil {
// 		part, err := writer.CreateFormFile("file", fileName)
// 		if err != nil {
// 			t.Fatalf("Failed to create form file: %v", err)
// 		}
// 		_, err = io.Copy(part, bytes.NewReader(fileContent))
// 		if err != nil {
// 			t.Fatalf("Failed to copy file content: %v", err)
// 		}
// 	}

// 	writer.Close()
// 	return body, writer.FormDataContentType()
// }

// func TestAddComment_Success_WithoutFile(t *testing.T) {
// 	// Создаем multipart form данные
// 	body, contentType := createCommentForm(t, "test-post-id", "Test User", "Test comment content", nil, "")

// 	// Создаем мок сервиса
// 	mockService := &mockPostService{}

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем HTTP запрос
// 	req := httptest.NewRequest("POST", "/comment", body)
// 	req.Header.Set("Content-Type", contentType)

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код редиректа
// 	if status := rr.Code; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}

// 	// Проверяем заголовок Location
// 	expectedLocation := "/post/test-post-id"
// 	if location := rr.Header().Get("Location"); location != expectedLocation {
// 		t.Errorf("expected location %s, got %s", expectedLocation, location)
// 	}
// }

// func TestAddComment_Success_WithFile(t *testing.T) {
// 	// Создаем тестовый файл
// 	fileContent := []byte("test file content")

// 	// Создаем multipart form данные с файлом
// 	body, contentType := createCommentForm(t, "test-post-id", "Test User", "Test comment content", fileContent, "test.txt")

// 	// Создаем мок сервиса
// 	mockService := &mockPostService{}

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем HTTP запрос
// 	req := httptest.NewRequest("POST", "/comment", body)
// 	req.Header.Set("Content-Type", contentType)

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код редиректа
// 	if status := rr.Code; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}

// 	// Проверяем заголовок Location
// 	expectedLocation := "/post/test-post-id"
// 	if location := rr.Header().Get("Location"); location != expectedLocation {
// 		t.Errorf("expected location %s, got %s", expectedLocation, location)
// 	}
// }

// func TestAddComment_ParseFormError(t *testing.T) {
// 	// Создаем мок сервиса
// 	mockService := &mockPostService{}

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем запрос с неправильным Content-Type
// 	req := httptest.NewRequest("POST", "/comment", strings.NewReader("invalid form data"))
// 	req.Header.Set("Content-Type", "application/json") // Неправильный тип для multipart form

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код ошибки
// 	if status := rr.Code; status != http.StatusBadRequest {
// 		t.Errorf("expected status %d, got %d", http.StatusBadRequest, status)
// 	}

// 	// Проверяем сообщение об ошибке
// 	if !strings.Contains(rr.Body.String(), "Unable to parse form") {
// 		t.Errorf("expected 'Unable to parse form' error message, got '%s'", rr.Body.String())
// 	}
// }

// func TestAddComment_EmptyFields(t *testing.T) {
// 	// Создаем multipart form данные с пустыми полями
// 	body, contentType := createCommentForm(t, "", "", "", nil, "")

// 	// Создаем мок сервиса
// 	mockService := &mockPostService{}

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем HTTP запрос
// 	req := httptest.NewRequest("POST", "/comment", body)
// 	req.Header.Set("Content-Type", contentType)

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код редиректа (должен быть успешным, даже с пустыми полями)
// 	if status := rr.Code; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}
// }

// func TestAddComment_ServiceError(t *testing.T) {
// 	// Создаем расширенный мок сервиса, который может возвращать ошибки
// 	type mockPostServiceWithError struct {
// 		mockPostService
// 		addCommentError error
// 	}

// 	// Переопределяем метод AddComment для возврата ошибки

// 	// Создаем multipart form данные
// 	body, contentType := createCommentForm(t, "test-post-id", "Test User", "Test comment content", nil, "")

// 	// Создаем мок сервиса с ошибкой
// 	mockService := &mockPostService{}
// 	// Мы не можем напрямую переопределить метод, поэтому создаем специальный мок

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем HTTP запрос
// 	req := httptest.NewRequest("POST", "/comment", body)
// 	req.Header.Set("Content-Type", contentType)

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код (в текущей реализации всегда редирект, даже при ошибке)
// 	if status := rr.Code; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}
// }

// func TestAddComment_MissingFileField(t *testing.T) {
// 	// Создаем multipart form данные без файла
// 	body, contentType := createCommentForm(t, "test-post-id", "Test User", "Test comment content", nil, "")

// 	// Создаем мок сервиса
// 	mockService := &mockPostService{}

// 	// Создаем хендлер
// 	handlerInstance := NewPostHandler(mockService)

// 	// Создаем HTTP запрос
// 	req := httptest.NewRequest("POST", "/comment", body)
// 	req.Header.Set("Content-Type", contentType)

// 	// Создаем recorder для записи ответа
// 	rr := httptest.NewRecorder()

// 	// Вызываем хендлер
// 	handlerInstance.AddComment(rr, req)

// 	// Проверяем статус код редиректа
// 	if status := rr.Code; status != http.StatusSeeOther {
// 		t.Errorf("expected status %d, got %d", http.StatusSeeOther, status)
// 	}
// }
