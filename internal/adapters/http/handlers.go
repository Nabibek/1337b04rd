package http

import (
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/pkg/session"
	"1337b04rd/internal/core/repository"
	"fmt"
	"io"
	"net/http"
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

	user, ok := session.GetSession(r)
	
	if !ok {
		newchar:=rickmorty.GetRandomCharacter(0).Name
		session.SetSession(w, newchar)
		user=newchar
	}

	var Newpost repository.Post

	Newpost.Name = r.FormValue("name")
	Newpost.Title = r.FormValue("subject")
	Newpost.Content = r.FormValue("comment")

	if Newpost.Name == "" {
		Newpost.Name = user
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		http.Error(w, "Error reading uploaded file", http.StatusInternalServerError)
		return
	}
	defer func() {
		if file != nil {
			file.Close()
		}
	}()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Read error", 500)
		return
	}

	err = s3.UploadToMinIO(fileHeader.Filename, fileBytes)
	if err != nil {
		http.Error(w, "Upload failed: "+err.Error(), 500)
		return
	}

	fmt.Fprintln(w, "File uploaded successfully to MinIO!")

	_ = db.InsertPost(Newpost)
	_ = db.Getposts()

	http.Redirect(w, r, "/createpost", http.StatusSeeOther)
}

func Homepage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/templates/site.html")
}
