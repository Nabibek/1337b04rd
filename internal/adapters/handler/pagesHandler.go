package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func (h *PostHandler) Homepage(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("%s requested", "Homepage")
	h.logger.Info(msg)

	posts, err := h.postService.GetRecentPosts(15)
	if err != nil {
		msg := fmt.Sprintf("Failed to get recent posts: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Unable to load posts", http.StatusInternalServerError)
		return
	}
	msg = fmt.Sprintf("Loaded %d recent posts", len(posts))
	h.logger.Info(msg)

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/catalog.html",
	)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse homepage templates: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", posts); err != nil {
		msg := fmt.Sprintf("Failed to render homepage template: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}

	msg = fmt.Sprintf("Homepage rendered %s", "successfully")
	h.logger.Info(msg)
}

func (h *PostHandler) Archivepage(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("%s requested", "Archive page")
	h.logger.Info(msg)

	if err := h.postService.ArchivePosts(15); err != nil {
		msg := fmt.Sprintf("ArchivePosts failed (not critical): %v", err)
		h.logger.Warn(msg)
		// не прерываем выполнение, просто лог
	}

	posts, err := h.postService.GetArchivedPosts()
	if err != nil {
		msg := fmt.Sprintf("Failed to get archived posts: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Unable to load archived posts", http.StatusInternalServerError)
		return
	}
	log.Printf("Loaded %d archived posts", len(posts))

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/archive.html",
	)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse archive templates: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", posts); err != nil {
		msg := fmt.Sprintf("Failed to render archive template: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}

	msg = fmt.Sprintf("Archive page rendered %s", "successfully")
	h.logger.Info(msg)
}
