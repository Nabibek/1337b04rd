package handler

import (
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
	"fmt"
	"html/template"
	"io"
	"net/http"
)

type PostHandler struct {
	postService ports.PostService
	logger      ports.Logger
}

func NewPostHandler(service ports.PostService, logger ports.Logger) *PostHandler {
	return &PostHandler{postService: service, logger: logger}
}

func (h *PostHandler) Handler(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("Serving post creation page")
	h.logger.Info(msg)
	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/create-post.html",
	)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse post creation templates:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base.html", nil); err != nil {
		msg := fmt.Sprintf("Failed to render post creation page:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("Attempting to create new post")
	h.logger.Info(msg)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		msg := fmt.Sprintf("Failed to parse multipart form:", err)
		h.logger.Error(msg)
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	var fileBytes []byte
	var fileName string

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		msg := fmt.Sprintf("Failed to retrieve file from form:", err)
		h.logger.Error(msg)
		http.Error(w, "File read error", http.StatusInternalServerError)
		return
	}

	if file != nil {
		defer file.Close()
		fileBytes, err = io.ReadAll(file)
		if err != nil {
			msg := fmt.Sprintf("Failed to read uploaded file:", err)
			h.logger.Error(msg)
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}
		fileName = fileHeader.Filename
		msg := fmt.Sprintf("File uploaded: %s (%d bytes)", fileName, len(fileBytes))
		h.logger.Info(msg)
	}

	newPost := domain.Post{
		Name:     r.FormValue("name"),
		Title:    r.FormValue("subject"),
		Content:  r.FormValue("comment"),
		FileName: fileName,
		FileData: fileBytes,
		Request:  r,
		Response: w,
	}

	if err := h.postService.CreatePost(newPost); err != nil {
		msg := fmt.Sprintf("Failed to save post:", err)
		h.logger.Error(msg)
		http.Error(w, "Failed to save post", http.StatusInternalServerError)
		return
	}

	msg = fmt.Sprintf("New post created successfully, redirecting to homepage")
	h.logger.Info(msg)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) ArchivePost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	msg := fmt.Sprintf("Viewing archived post: ID=%s", id)
	h.logger.Info(msg)

	archivedPost, err := h.postService.GetArchivedPostByID(id)
	if err != nil {
		msg := fmt.Sprintf("Failed to load archived post (ID=%s): %v", id, err)
		h.logger.Error(msg)
		http.Error(w, "Unable to load archived post", http.StatusInternalServerError)
		return
	}

	comments, err := h.postService.GetCommentsForPost(id)
	if err != nil {
		msg := fmt.Sprintf("Failed to load comments for archived post (ID=%s): %v", id, err)
		h.logger.Warn(msg)
	}

	data := struct {
		Post     domain.Post
		Comments []*domain.Comment
	}{
		Post:     archivedPost,
		Comments: comments,
	}

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/archive-post.html",
	)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse archive post templates:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		msg := fmt.Sprintf("Failed to render archive post page:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	msg := fmt.Sprintf("Viewing post: ID=%s", id)
	h.logger.Info(msg)

	post, err := h.postService.GetPostByID(id)
	if err != nil {
		msg := fmt.Sprintf("Failed to retrieve post (ID=%s): %v", id, err)
		h.logger.Error(msg)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := h.postService.GetCommentsForPost(id)
	if err != nil {
		msg := fmt.Sprintf("Failed to retrieve comments for post (ID=%s): %v", id, err)
		h.logger.Error(msg)
		http.Error(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}

	data := struct {
		Post     domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	tmpl, err := template.New("base.html").ParseFiles(
		"static/templates/base.html",
		"static/templates/post-detail.html",
	)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse post detail templates:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		msg := fmt.Sprintf("Failed to render post detail page:", err)
		h.logger.Error(msg)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	msg = fmt.Sprintf("Post page rendered successfully: ID=%s", id)
	h.logger.Info(msg)
}
