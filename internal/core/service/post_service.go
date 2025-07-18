// internal/core/usecase/post_service.go
package service

import (
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
	"1337b04rd/pkg/session"
	"io"
	"log"
	"net/http"
	"time"
)

type PostService struct {
	repo ports.PostRepository
	characterProvider ports.CharacterProvider
	sessionManager  ports.SessionManager
}

func NewPostService(repo ports.PostRepository,
	characterProvider ports.CharacterProvider,
	sessionManager ports.SessionManager,
	) *PostService {
	return &PostService{repo: repo, characterProvider: characterProvider, sessionManager: sessionManager}
}

func (s *PostService) CreatePost(post domain.Post) error {
	id, ok := session.GetSession(post.Request)

	var character domain.Character

	if ok {
		character = s.characterProvider.GetRandomCharacter(id)
	} else {
		character = s.characterProvider.GetRandomCharacter(0)
		s.characterProvider.InsertCharacter(character)
		s.sessionManager.SetSession(post.Response, character.ID)
	}

	var imageURL string
	if len(input.FileData) > 0 {
		var err error
		imageURL, err = s.fileUploader.U
	}
	Newpost.CharacterID = character.ID

	if Newpost.Name == "" {
		Newpost.Name = character.Name
	}

	if file != nil {
		defer file.Close()

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "Read error", http.StatusInternalServerError)
			return
		}

		// Upload to MinIO and get accessible URL
		url, err := s3.UploadToMinIO(fileHeader.Filename, fileBytes)
		if err != nil {
			http.Error(w, "Upload failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Ensure URL is accessible - you might need to modify this based on your MinIO setup
		Newpost.ImageURL = url
		log.Printf("Uploaded image to: %s", url)
	}

	post.CreatedAt = time.Now()
	return s.repo.InsertPost(post)
}

func (s *PostService) GetRecentPosts(minutes int) ([]domain.Post, error) {
	return s.repo.GetRecentPosts(time.Duration(minutes) * time.Minute)
}

func (s *PostService) ArchiveOldPosts(minutes int) error {
	return s.repo.ArchivePosts(time.Duration(minutes) * time.Minute)
}
