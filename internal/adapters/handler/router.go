package handler

import (
	// "1337b04rd/internal/core/repository"
	// "1337b04rd/internal/adapters/db"
	"net/http"
	// "text/template"
)

func NewRouter(handler *PostHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", handler.Homepage)
	mux.HandleFunc("GET /createpost", handler.Handler)
	mux.HandleFunc("GET /archive", handler.Archivepage)
	mux.HandleFunc("GET /archive/{id}", handler.ArchivePost)
	mux.HandleFunc("POST /createpost", handler.CreatePost)
	mux.HandleFunc("GET /post/{id}", handler.ViewPost)
	mux.HandleFunc("POST /comment", handler.AddComment)

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return mux
}
