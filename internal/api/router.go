package router

import "net/http"

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/",Homepage)
	mux.HandleFunc("/createpost", Handler)
	mux.HandleFunc("/submit-post", CreatePost)
	return mux
}
