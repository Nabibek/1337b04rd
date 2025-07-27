package handler

import (
	"html/template"
	"io"
	"log"
	"net/http"

	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type PostHandler struct {
	postService ports.PostService
}

func NewPostHandler(service ports.PostService) *PostHandler {
	return &PostHandler{postService: service}
}

func (h *PostHandler) Handler(w http.ResponseWriter, r *http.Request) {
	log.Println("[INFO] Serving post creation page")
	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/create-post.html",
	)
	if err != nil {
		log.Println("[ERROR] Failed to parse post creation templates:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base.html", nil); err != nil {
		log.Println("[ERROR] Failed to render post creation page:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	log.Println("[INFO] Attempting to create new post")
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Println("[ERROR] Failed to parse multipart form:", err)
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	var fileBytes []byte
	var fileName string

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		log.Println("[ERROR] Failed to retrieve file from form:", err)
		http.Error(w, "File read error", http.StatusInternalServerError)
		return
	}

	if file != nil {
		defer file.Close()
		fileBytes, err = io.ReadAll(file)
		if err != nil {
			log.Println("[ERROR] Failed to read uploaded file:", err)
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}
		fileName = fileHeader.Filename
		log.Printf("[INFO] File uploaded: %s (%d bytes)", fileName, len(fileBytes))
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
		log.Println("[ERROR] Failed to save post:", err)
		http.Error(w, "Failed to save post", http.StatusInternalServerError)
		return
	}

	log.Println("[INFO] New post created successfully, redirecting to homepage")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) ArchivePost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	log.Printf("[INFO] Viewing archived post: ID=%s", id)

	archivedPost, err := h.postService.GetArchivedPostByID(id)
	if err != nil {
		log.Printf("[ERROR] Failed to load archived post (ID=%s): %v", id, err)
		http.Error(w, "Unable to load archived post", http.StatusInternalServerError)
		return
	}

	comments, err := h.postService.GetCommentsForPost(id)
	if err != nil {
		log.Printf("[WARN] Failed to load comments for archived post (ID=%s): %v", id, err)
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
		log.Println("[ERROR] Failed to parse archive post templates:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Println("[ERROR] Failed to render archive post page:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	log.Printf("[INFO] Viewing post: ID=%s", id)

	post, err := h.postService.GetPostByID(id)
	if err != nil {
		log.Printf("[ERROR] Failed to retrieve post (ID=%s): %v", id, err)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := h.postService.GetCommentsForPost(id)
	if err != nil {
		log.Printf("[ERROR] Failed to retrieve comments for post (ID=%s): %v", id, err)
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
		log.Println("[ERROR] Failed to parse post detail templates:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Println("[ERROR] Failed to render post detail page:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	log.Printf("[INFO] Post page rendered successfully: ID=%s", id)
}
