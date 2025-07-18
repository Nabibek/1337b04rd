package ports

import (
	"1337b04rd/internal/core/domain"
	"net/http"
	"time"
)

// core/repository/post_repository.go
type PostRepository interface {
	InsertPost(post domain.Post) error
	GetRecentPosts(duration time.Duration) ([]domain.Post, error)
	GetPostByID(id string) (domain.Post, error)
	ArchivePosts(expireInMinutes time.Duration) error
	GetArchivedPosts() ([]domain.Post, error)
	GetArchivedPostByID(id string) (domain.Post, error)
}

type CharacterProvider interface {
	InsertCharacter(character domain.Character)
	GetRandomCharacter(id int) domain.Character
}

type SessionManager interface {
	SetSession(w http.ResponseWriter, id int)
	GetSession(r *http.Request) (int, bool)
}
