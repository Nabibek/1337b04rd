package ports

import (
	"net/http"
	"time"

	"1337b04rd/internal/core/domain"
)

type PostService interface {
	CreatePost(post domain.Post) error
	GetPostByID(id string) (domain.Post, error)
	GetArchivedPostByID(id string) (domain.Post, error)
	GetCommentsForPost(id string) ([]*domain.Comment, error)
	AddComment(w http.ResponseWriter, r *http.Request, comment domain.Comment) error
	GetRecentPosts(minutes int) ([]domain.Post, error)
	ArchiveOldPosts(minutes int) error
	ArchivePosts(expireInMinutes time.Duration) error
	GetArchivedPosts() ([]domain.Post, error)
}
