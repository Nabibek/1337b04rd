package router

import "net/http"

func Handler(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w, r, "static/templates/create-post.html")
}