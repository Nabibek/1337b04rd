package router

import (
	"net/http"
	"fmt"
)


func Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/templates/create-post.html")
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	subject := r.FormValue("subject")
	comment := r.FormValue("comment")
	
	file, header, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		http.Error(w, "Error reading uploaded file", http.StatusInternalServerError)
		return
	}
	defer func() {
		if file != nil {
			file.Close()
		}
	}()

	fmt.Println(">>> POST DATA <<<")
	fmt.Println("Name:", name)
	fmt.Println("Subject:", subject)
	fmt.Println("Comment:", comment)
	if header != nil {
		fmt.Println("Uploaded File:", header.Filename)
	} else {
		fmt.Println("No file uploaded.")
	}
}

func Homepage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/templates/site.html")
}