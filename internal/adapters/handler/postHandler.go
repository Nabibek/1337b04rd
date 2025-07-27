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
	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/create-post.html",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "base.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	var fileBytes []byte
	var fileName string

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		http.Error(w, "File read error", http.StatusInternalServerError)
		return
	}

	if file != nil {
		defer file.Close()
		fileBytes, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}
		fileName = fileHeader.Filename
	}

	Newpost := domain.Post{
		Name:     r.FormValue("name"),
		Title:    r.FormValue("subject"),
		Content:  r.FormValue("comment"),
		FileName: fileName,
		FileData: fileBytes,
		Request:  r,
		Response: w,
	}

	err = h.postService.CreatePost(Newpost)
	if err != nil {
		http.Error(w, "Failed to save post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) ArchivePost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	archivedPost, err := h.postService.GetArchivedPostByID(id)
	if err != nil {
		log.Printf("Error getting arhived posts: %v", err)
		http.Error(w, "Unable to load archived posts", http.StatusInternalServerError)
		return
	}
	comments, err := h.postService.GetCommentsForPost(id)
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	post, err := h.postService.GetPostByID(id)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := h.postService.GetCommentsForPost(id)
	if err != nil {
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
	log.Print("data", data)
	tmpl, err := template.New("base.html").ParseFiles(
		"static/templates/base.html",
		"static/templates/post-detail.html",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
