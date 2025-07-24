package handler

import (
	"1337b04rd/internal/core/domain"
	"io"
	"net/http"
	"time"
)

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
	}

	http.Redirect(w, r, "/post/"+comment.PostID, http.StatusSeeOther) // or redirect to /post/:id
}
