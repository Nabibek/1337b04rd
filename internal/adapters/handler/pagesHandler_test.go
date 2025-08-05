package handler

// import (
// 	"net/http"
// 	"net/http/httptest"
// 	"os"
// 	"strings"
// 	"testing"
// )

// func TestHomepage(t *testing.T) {
// 	handler := &PostHandler{
// 		postService: &mockPostService{},
// 	}

// 	// Создаём временные шаблоны
// 	tmplBase := `{{define "base.html"}}{{range .}}<h1>{{.Title}}</h1>{{end}}{{end}}`
// 	tmplCatalog := `{{define "catalog.html"}}{{end}}`
// 	writeTempTemplateFile(t, "static/templates/base.html", tmplBase)
// 	writeTempTemplateFile(t, "static/templates/catalog.html", tmplCatalog)

// 	req := httptest.NewRequest("GET", "/", nil)
// 	w := httptest.NewRecorder()

// 	handler.Homepage(w, req)

// 	resp := w.Result()
// 	if resp.StatusCode != http.StatusOK {
// 		t.Errorf("expected status 200, got %d", resp.StatusCode)
// 	}
// }

// func TestArchivepage(t *testing.T) {
// 	handler := &PostHandler{
// 		postService: &mockPostService{},
// 	}

// 	// Создаём временные шаблоны
// 	tmplBase := `{{define "base.html"}}{{range .}}<p>{{.Title}}</p>{{end}}{{end}}`
// 	tmplArchive := `{{define "archive.html"}}{{end}}`
// 	writeTempTemplateFile(t, "static/templates/base.html", tmplBase)
// 	writeTempTemplateFile(t, "static/templates/archive.html", tmplArchive)

// 	req := httptest.NewRequest("GET", "/archive", nil)
// 	w := httptest.NewRecorder()

// 	handler.Archivepage(w, req)

// 	resp := w.Result()
// 	if resp.StatusCode != http.StatusOK {
// 		t.Errorf("expected status 200, got %d", resp.StatusCode)
// 	}
// }

// // Вспомогательная функция для создания временных шаблонов
// func writeTempTemplateFile(t *testing.T, path string, content string) {
// 	t.Helper()

// 	parts := strings.Split(path, "/")
// 	if len(parts) > 2 {
// 		_ = createDir(parts[:len(parts)-1])
// 	}

// 	err := os.WriteFile(path, []byte(content), 0o644)
// 	if err != nil {
// 		t.Fatalf("cannot create template file %s: %v", path, err)
// 	}
// }

// func createDir(pathParts []string) error {
// 	path := ""
// 	for _, part := range pathParts {
// 		path += part + "/"
// 		if err := os.MkdirAll(path, 0o755); err != nil {
// 			return err
// 		}
// 	}
// 	return nil
// }
