package http

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"internal/domain"
)

type BoardHandler struct {
	service *domain.BoardService
}

func NewBoardHandler(service *domain.BoardService) *BoardHandler {
	return &BoardHandler{service: service}
}

func (h *BoardHandler) GetCatalog(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetCatalog()
	if err != nil {
		slog.Error("failed to get catalog", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	renderTemplate(w, "catalog.html", map[string]interface{}{
		"Posts": posts,
	})
}

func (h *BoardHandler) GetArchive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetArchive()
	if err != nil {
		slog.Error("failed to get archive", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	renderTemplate(w, "archive.html", map[string]interface{}{
		"Posts": posts,
	})
}

func (h *BoardHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	post, err := h.service.GetPost(postID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to get post", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	templateName := "post.html"
	if post.IsDeleted {
		templateName = "archive-post.html"
	}

	renderTemplate(w, templateName, map[string]interface{}{
		"Post": post,
	})
}

func (h *BoardHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value("user").(*domain.User)

	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	var imageData []byte
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageData, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Failed to read image", http.StatusInternalServerError)
			return
		}
	} else if err != http.ErrMissingFile {
		http.Error(w, "Invalid image upload", http.StatusBadRequest)
		return
	}

	post, err := h.service.CreatePost(title, content, imageData, *user)
	if err != nil {
		slog.Error("failed to create post", "error", err)
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts/"+post.ID, http.StatusSeeOther)
}

func (h *BoardHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value("user").(*domain.User)
	postID := r.PathValue("id")

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	parentID := r.FormValue("parent_id")

	_, err = h.service.AddComment(postID, parentID, content, *user)
	if err != nil {
		slog.Error("failed to add comment", "error", err)
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts/"+postID, http.StatusSeeOther)
}

func (h *BoardHandler) UpdateUserName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value("user").(*domain.User)

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateUserName(user.SessionID, name)
	if err != nil {
		slog.Error("failed to update user name", "error", err)
		http.Error(w, "Failed to update name", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
