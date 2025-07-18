package http

import (
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/service"
	"1337b04rd/pkg/session"
	"io"
	"log"
	"net/http"
	"html/template"
	"time"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(service *service.PostService) *PostHandler {
	return &PostHandler{postService: service}
}

func (h *PostHandler) Handler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
        "static/templates/base.html",
        "static/templates/create-post.html",
    )
	if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    err = tmpl.ExecuteTemplate(w, "base.html", nil)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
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

    Newpost := domain.Post{
		Name:    r.FormValue("name"),
		Title:   r.FormValue("subject"),
		Content: r.FormValue("comment"),
        FileName: fileName,
        FileData: fileBytes,
        Request: r,
        Response: w,
	}

	err = h.postService.CreatePost(Newpost)
    if err != nil {
        http.Error(w, "Failed to save post", http.StatusInternalServerError)
        return
    }

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) Homepage(w http.ResponseWriter, r *http.Request) {
    posts, err := db.GetRecentPosts(15)
    if err != nil {
        log.Printf("Error getting posts: %v", err)
        http.Error(w, "Unable to load posts", http.StatusInternalServerError)
        return
    }

	tmpl, err := template.ParseFiles(
        "static/templates/base.html",
        "static/templates/catalog.html",
    )
    
    if err != nil {
        log.Printf("Error parsing template: %v", err)
        http.Error(w, "Error loading page", http.StatusInternalServerError)
        return
    }

    err = tmpl.ExecuteTemplate(w, "base.html", posts)
    if err != nil {
        log.Printf("Error executing template: %v", err)
        http.Error(w, "Error rendering page", http.StatusInternalServerError)
    }
}

func (h *PostHandler) Archivepage(w http.ResponseWriter, r *http.Request) {
	err := db.ArchivePosts(15)
	if err!= nil{
		log.Fatal(err)
		return
	}

	posts, err := db.GetArchivedPosts()
    if err != nil {
        log.Printf("Error getting posts: %v", err)
        http.Error(w, "Unable to load posts", http.StatusInternalServerError)
        return
    }

    tmpl, err := template.ParseFiles(
        "static/templates/base.html",
        "static/templates/archive.html",
    )
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    err = tmpl.ExecuteTemplate(w, "base.html", posts)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func (h *PostHandler) ArchivePost(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
	archivedPost, err := db.GetArchivedPostByID(id)
	if err != nil {
        log.Printf("Error getting arhived posts: %v", err)
        http.Error(w, "Unable to load archived posts", http.StatusInternalServerError)
        return
	}
	comments, err := db.GetCommentsForPost(id)
    data := struct {
        Post     domain.Post
        Comments []domain.Comment
    }{
        Post:     archivedPost,
        Comments: comments,
    }

	tmpl, err := template.ParseFiles(
        "static/templates/base.html",
        "static/templates/archive-post.html",
    )

	if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    err = tmpl.ExecuteTemplate(w, "base.html", data)
	
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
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
		db.InsertCharacter(character)
		session.SetSession(w, character.ID)
		n = character.ID
	}

	comment := domain.Comment{
		PostID: r.FormValue("postid"),
		CharacterID: n,
		Name: r.FormValue("name"),
		Content: r.FormValue("content"),
		CreatedAt: time.Now(),
	}

	if comment.Name == "" {
        comment.Name = character.Name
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

		url, err := s3.UploadToMinIO(fileHeader.Filename, fileBytes)
		if err != nil {
			http.Error(w, "Upload failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		
		comment.ImageURL = url
	} else {
		log.Println("No file uploaded — skipping upload step")
	}

	// Save comment to DB
	err = db.AddComment(comment)
	if err != nil {
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/post/" + comment.PostID, http.StatusSeeOther) // or redirect to /post/:id

}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    post, err := db.GetPostByID(id)
    if err != nil {
        http.Error(w, "Post not found", http.StatusNotFound)
        return
    }

    comments, err := db.GetCommentsForPost(id)
    if err != nil {
        http.Error(w, "Failed to load comments", http.StatusInternalServerError)
        return
    }

    data := struct {
        Post     domain.Post
        Comments []domain.Comment
    }{
        Post:     post,
        Comments: comments,
    }

    tmpl, err := template.ParseFiles(
        "static/templates/base.html",
        "static/templates/post-detail.html",
    )
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    err = tmpl.ExecuteTemplate(w, "base.html", data)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}