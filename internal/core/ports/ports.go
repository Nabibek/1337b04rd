package ports

import (
	"1337b04rd/internal/core/domain"
	"net/http"
	"time"
)

type PostRepository interface {
	InsertPost(post domain.Post) error
	GetRecentPosts(duration time.Duration) ([]domain.Post, error)
	GetPostByID(id string) (domain.Post, error)
	ArchivePosts(expireInMinutes time.Duration) error
	GetArchivedPosts() ([]domain.Post, error)
	GetArchivedPostByID(id string) (domain.Post, error)
}

type CommentRepository interface {
	AddComment(comment domain.Comment) error
	GetCommentsForPost(postID string) ([]domain.Comment, error)
}

type CharacterRepository interface {
	InsertCharacter(character domain.Character) error
}

type CharacterProvider interface {
	GetCharacter(id int) domain.Character
}

type SessionManager interface {
	SetSession(w http.ResponseWriter, id int)
	GetSession(r *http.Request) (int, bool)
}

type MinioUploader interface {
	UploadToMinIO(filename, bucketType string, fileBytes []byte) (string, error)
}

type Logger interface {
	Info(msg string)
	Error(msg string)
	Debug(msg string)
}
