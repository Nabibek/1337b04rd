package http

import (
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/core/repository"
	"1337b04rd/pkg/session"
	"fmt"
	"io"
	"log"
	"net/http"
	"text/template"
	"time"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("static/templates/create-post.html")
	tmpl.Execute(w, nil)
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	Newpost := repository.Post{
		Name:    r.FormValue("name"),
		Title:   r.FormValue("subject"),
		Content: r.FormValue("comment"),
	}

	id, ok := session.GetSession(r)

	var character rickmorty.Character

	if ok {
		character = rickmorty.GetRandomCharacter(id)
	} else {
		character = rickmorty.GetRandomCharacter(0)
		session.SetSession(w, character.ID)
	}
	Newpost.ImageURL = character.Image

	if Newpost.Name == "" {
		Newpost.Name = character.Name
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		http.Error(w, "Error reading uploaded file", http.StatusInternalServerError)
		return
	}

	var fileBytes []byte
	if file != nil {
		defer file.Close()

		fileBytes, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}

		err = s3.UploadToMinIO(fileHeader.Filename, fileBytes)
		if err != nil {
			http.Error(w, "Upload failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "File uploaded successfully to MinIO!")

	} else {
		log.Println("No file uploaded — skipping upload step")
	}

	_ = db.InsertPost(Newpost)

	http.Redirect(w, r, "/createpost", http.StatusSeeOther)
}

func Homepage(w http.ResponseWriter, r *http.Request) {
	posts, err := db.Getposts()
	if err != nil {
		http.Error(w, "Unable to load posts", http.StatusInternalServerError)
		return
	}

	tmpl, _ := template.ParseFiles("static/templates/catalog.html")

	tmpl.Execute(w, posts)
}

func Archivepage(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("static/templates/archive.html")
	tmpl.Execute(w, nil)
}

func AddComment(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	n, ok := session.GetSession(r)
	var character rickmorty.Character

	if ok {
		character = rickmorty.GetRandomCharacter(n)
	} else {
		character = rickmorty.GetRandomCharacter(0)
		session.SetSession(w, character.ID)
		n = character.ID
	}

	comment := repository.Comment{
		PostID: r.FormValue("postid"),
		CharacterID: n,
		Name: r.FormValue("name"),
		Content: r.FormValue("content"),
		CreatedAt: time.Now(),
	}

	// Save comment to DB
	err = db.AddComment(comment)
	if err != nil {
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther) // or redirect to /post/:id
}
