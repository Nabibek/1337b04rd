package handler

import (
	"1337b04rd/internal/core/service"
	"html/template"
	"log"
	"net/http"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(service *service.PostService) *PostHandler {
	return &PostHandler{postService: service}
}

func (h *PostHandler) Homepage(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetRecentPosts(15)
	if err != nil {
		log.Printf("Error getting posts: %v", err)
		http.Error(w, "Unable to load posts", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/catalog.html",
	)
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base.html", posts)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
	}
}

func (h *PostHandler) Archivepage(w http.ResponseWriter, r *http.Request) {
	err := h.postService.ArchivePosts(15)
	if err != nil {
		log.Fatal(err)
		return
	}

	posts, err := h.postService.GetArchivedPosts()
	if err != nil {
		log.Printf("Error getting posts: %v", err)
		http.Error(w, "Unable to load posts", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/archive.html",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "base.html", posts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
