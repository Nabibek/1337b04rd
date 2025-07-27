package handler

import (
	"io"
	"log"
	"net/http"
	"time"

	"1337b04rd/internal/core/domain"
)

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Println("[ERROR] Failed to parse form:", err)
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}
	log.Println("[INFO] Form parsed successfully")

	var fileBytes []byte
	var fileName string

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		log.Println("[ERROR] Failed to read uploaded file:", err)
		http.Error(w, "File read error", http.StatusInternalServerError)
		return
	}

	if file != nil {
		defer file.Close()
		fileBytes, err = io.ReadAll(file)
		if err != nil {
			log.Println("[ERROR] Failed to read file bytes:", err)
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}
		fileName = fileHeader.Filename
		log.Println("[INFO] File uploaded:", fileName)
	}

	parentID := r.FormValue("parentid")
	var parentIDPtr *string
	if parentID != "" {
		parentIDPtr = &parentID
	}

	comment := domain.Comment{
		PostID:    r.FormValue("postid"),
		ParentID:  parentIDPtr,
		Name:      r.FormValue("name"),
		Content:   r.FormValue("content"),
		FileBytes: fileBytes,
		FileName:  fileName,
		CreatedAt: time.Now(),
	}

	err = h.postService.AddComment(w, r, comment)
	if err != nil {
		log.Println("[ERROR] Failed to save comment:", err)
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
		return
	}

	log.Println("[INFO] Comment saved successfully for PostID:", comment.PostID)
	http.Redirect(w, r, "/post/"+comment.PostID, http.StatusSeeOther)
}
