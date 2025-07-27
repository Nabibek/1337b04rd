package handler

import (
	"html/template"
	"log"
	"net/http"
)

func (h *PostHandler) Homepage(w http.ResponseWriter, r *http.Request) {
	log.Println("[INFO] Homepage requested")

	posts, err := h.postService.GetRecentPosts(15)
	if err != nil {
		log.Println("[ERROR] Failed to get recent posts:", err)
		http.Error(w, "Unable to load posts", http.StatusInternalServerError)
		return
	}
	log.Printf("[INFO] Loaded %d recent posts", len(posts))

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/catalog.html",
	)
	if err != nil {
		log.Println("[ERROR] Failed to parse homepage templates:", err)
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", posts); err != nil {
		log.Println("[ERROR] Failed to render homepage template:", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}

	log.Println("[INFO] Homepage rendered successfully")
}

func (h *PostHandler) Archivepage(w http.ResponseWriter, r *http.Request) {
	log.Println("[INFO] Archive page requested")

	if err := h.postService.ArchivePosts(15); err != nil {
		log.Println("[WARN] ArchivePosts failed (not critical):", err)
		// не прерываем выполнение, просто лог
	}

	posts, err := h.postService.GetArchivedPosts()
	if err != nil {
		log.Println("[ERROR] Failed to get archived posts:", err)
		http.Error(w, "Unable to load archived posts", http.StatusInternalServerError)
		return
	}
	log.Printf("[INFO] Loaded %d archived posts", len(posts))

	tmpl, err := template.ParseFiles(
		"static/templates/base.html",
		"static/templates/archive.html",
	)
	if err != nil {
		log.Println("[ERROR] Failed to parse archive templates:", err)
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", posts); err != nil {
		log.Println("[ERROR] Failed to render archive template:", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}

	log.Println("[INFO] Archive page rendered successfully")
}
