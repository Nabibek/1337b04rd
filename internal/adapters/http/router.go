package http

import "net/http"

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", Homepage)
	mux.HandleFunc("GET /createpost", Handler)
	mux.HandleFunc("POST /createpost", CreatePost)
	return mux
}
