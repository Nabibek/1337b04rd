package http

import (
	// "1337b04rd/internal/core/repository"
	// "1337b04rd/internal/adapters/db"
	"net/http"
	// "text/template"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", Homepage)
	mux.HandleFunc("GET /createpost", Handler)
	mux.HandleFunc("GET /archive", Archivepage)
	mux.HandleFunc("GET /archive/{id}", ArchivePost)
	mux.HandleFunc("POST /createpost", CreatePost)
	mux.HandleFunc("GET /post/{id}", ViewPost) // Add this new handler
	mux.HandleFunc("POST /comment", AddComment)

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return mux
}