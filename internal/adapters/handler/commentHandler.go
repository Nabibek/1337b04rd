package handler

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"1337b04rd/internal/core/domain"
)

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		msg := fmt.Sprintf("Failed to parse form: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}
	msg := fmt.Sprintf("[Form parsed  %s", "successfully")
	h.logger.Info(msg)

	var fileBytes []byte
	var fileName string

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		msg := fmt.Sprintf("Failed to read uploaded file: %v", err)
		h.logger.Error(msg)
		http.Error(w, "File read error", http.StatusInternalServerError)
		return
	}

	if file != nil {
		defer file.Close()
		fileBytes, err = io.ReadAll(file)
		if err != nil {
			msg := fmt.Sprintf("Failed to read file bytes: %v", err)
			h.logger.Error(msg)
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}
		fileName = fileHeader.Filename
		msg := fmt.Sprintf("[File uploaded: %s", fileName)
		h.logger.Info(msg)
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
		msg := fmt.Sprintf("Failed to save comment: %v", err)
		h.logger.Error(msg)
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
		return
	}

	msg = fmt.Sprintf("[Comment saved successfully for PostID: %s", comment.PostID)
	h.logger.Info(msg)
	http.Redirect(w, r, "/post/"+comment.PostID, http.StatusSeeOther)
}
