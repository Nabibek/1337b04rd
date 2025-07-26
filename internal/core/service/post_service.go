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
	postrepo          ports.PostRepository
	characterProvider ports.CharacterProvider
	sessionManager    ports.SessionManager
	uploader          ports.MinioUploader
	commentrepo       ports.CommentRepository
	characterrepo     ports.CharacterRepository
}

func NewPostService(
	postrepo ports.PostRepository,
	characterProvider ports.CharacterProvider,
	sessionManager ports.SessionManager,
	uploader ports.MinioUploader,
	commentrepo ports.CommentRepository,
	characterrepo ports.CharacterRepository,
) *PostService {
	return &PostService{
		postrepo:          postrepo,
		characterProvider: characterProvider,
		sessionManager:    sessionManager,
		uploader:          uploader,
		commentrepo:       commentrepo,
		characterrepo:     characterrepo,
	}
}

func (s *PostService) CreatePost(post domain.Post) error {
	id, ok := s.sessionManager.GetSession(post.Request)

	var character domain.Character

	if ok {
		character = s.characterProvider.GetRandomCharacter(id)
	} else {
		character = s.characterProvider.GetRandomCharacter(0)
		s.characterrepo.InsertCharacter(character)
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
	}

	if newPost.Name == "" {
		newPost.Name = character.Name
	}

	return s.postrepo.InsertPost(newPost)
}

func (s *PostService) GetRecentPosts(minutes int) ([]domain.Post, error) {
	return s.postrepo.GetRecentPosts(time.Duration(minutes) * time.Minute)
}

func (s *PostService) ArchiveOldPosts(minutes int) error {
	return s.postrepo.ArchivePosts(time.Duration(minutes) * time.Minute)
}

func (s *PostService) GetPostByID(id string) (domain.Post, error) {
	return s.postrepo.GetPostByID(id)
}

func (s *PostService) ArchivePosts(expireInMinutes time.Duration) error {
	return s.postrepo.ArchivePosts(expireInMinutes)
}

func (s *PostService) GetArchivedPosts() ([]domain.Post, error) {
	return s.postrepo.GetArchivedPosts()
}

func (s *PostService) GetArchivedPostByID(id string) (domain.Post, error) {
	return s.postrepo.GetArchivedPostByID(id)
}

func (s *PostService) AddComment(w http.ResponseWriter, r *http.Request, comment domain.Comment) error {
	n, ok := s.sessionManager.GetSession(r)
	var character domain.Character

	if ok {
		character = s.characterProvider.GetRandomCharacter(n)
	} else {
		character = s.characterProvider.GetRandomCharacter(0)
		s.characterrepo.InsertCharacter(character)
		s.sessionManager.SetSession(w, character.ID)
		n = character.ID
	}
	if comment.Name == "" {
		comment.Name = character.Name
	}

	var imageURL string
	if len(comment.FileBytes) > 0 {
		var err error
		imageURL, err = s.uploader.UploadToMinIO(comment.FileName, comment.FileBytes)
		if err != nil {
			return fmt.Errorf("upload failed: %w", err)
		}
	}

	newComment := domain.Comment{
		PostID:      comment.PostID,
		CharacterID: n,
		ImageURL:    imageURL,
		Name:        comment.Name,
		Content:     comment.Content,
	}

	// Save comment to DB
	err := s.commentrepo.AddComment(newComment)
	if err != nil {
		http.Error(w, "Failed to save comment", http.StatusInternalServerError)
		return err
	}
	return err
}

func (s *PostService) GetCommentsForPost(id string) ([]domain.Comment, error) {
	return s.commentrepo.GetCommentsForPost(id)
}
