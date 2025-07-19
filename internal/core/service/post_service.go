// internal/core/usecase/post_service.go
package service

import (
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
	"fmt"
	"net/http"
	"time"
)

type PostService struct {
	repo              ports.PostRepository
	characterProvider ports.CharacterProvider
	sessionManager    ports.SessionManager
	uploader          ports.MinioUploader
}

func NewPostService(
	repo ports.PostRepository,
	characterProvider ports.CharacterProvider,
	sessionManager ports.SessionManager,
	uploader ports.MinioUploader,
) *PostService {
	return &PostService{
		repo:              repo,
		characterProvider: characterProvider,
		sessionManager:    sessionManager,
		uploader:          uploader,
	}
}

func (s *PostService) CreatePost(post domain.Post) error {
	id, ok := s.sessionManager.GetSession(post.Request)

	var character domain.Character

	if ok {
		character = s.characterProvider.GetRandomCharacter(id)
	} else {
		character = s.characterProvider.GetRandomCharacter(0)
		s.characterProvider.InsertCharacter(character)
		s.sessionManager.SetSession(post.Response, character.ID)
	}

	var imageURL string
	if len(post.FileData) > 0 {
		var err error
		imageURL, err = s.uploader.UploadToMinIO(post.FileName, post.FileData)
		if err != nil {
			return fmt.Errorf("upload failed: %w", err)
		}
	}

	newPost := domain.Post{
		CharacterID: character.ID,
		Name:        post.Name,
		Title:       post.Title,
		Content:     post.Content,
		ImageURL:    imageURL,
		CreatedAt:   time.Now(),
	}

	if newPost.Name == "" {
		newPost.Name = character.Name
	}

	return s.repo.InsertPost(post)
}

func (s *PostService) GetRecentPosts(minutes int) ([]domain.Post, error) {
	return s.repo.GetRecentPosts(time.Duration(minutes) * time.Minute)
}

func (s *PostService) ArchiveOldPosts(minutes int) error {
	return s.repo.ArchivePosts(time.Duration(minutes) * time.Minute)
}

func (s *PostService) GetPostByID(id string) (domain.Post, error) {
	return s.repo.GetPostByID(id)
}

func (s *PostService) ArchivePosts(expireInMinutes time.Duration) error {
}

func (s *PostService) GetArchivedPosts() ([]domain.Post, error) {
	return s.repo.GetArchivedPosts()
}

func (s *PostService) GetArchivedPostByID(id string) (domain.Post, error) {
	return s.repo.GetArchivedPostByID(id)
}

func (s *PostService) AddCommentWithFile(r *http.Request, w http.ResponseWriter) error {
	// Parse form, get session, upload to MinIO, etc.
	// then call repositories
}
