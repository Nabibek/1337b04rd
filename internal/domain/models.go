package domain

import "time"

type Post struct {
	ID        string
	Title     string
	Content   string
	ImageURL  string
	User      User
	CreatedAt time.Time
	Comments  []Comment
}

type Comment struct {
	ID        string
	PostID    string
	ParentID  string // for replies
	Content   string
	User      User
	CreatedAt time.Time
}

type User struct {
	SessionID string
	Name      string
	AvatarURL string
}

// internal/domain/repository.go
type PostRepository interface {
	CreatePost(post Post) error
	GetPosts() ([]Post, error)
	GetPostByID(id string) (Post, error)
	DeleteExpiredPosts() error
}

type UserRepository interface {
	GetOrCreate(sessionID string) (*User, error)
	UpdateName(sessionID, name string) error
}

type S3Storage interface {
	Upload(file []byte, filename string) (string, error)
}

type AvatarService interface {
	GetRandomAvatar() (Avatar, error)
}

// internal/domain/service.go
type BoardService struct {
	postRepo     PostRepository
	userRepo     UserRepository
	avatarClient AvatarClient
}

func NewBoardService(pr PostRepository, ur UserRepository, ac AvatarClient) *BoardService {
	return &BoardService{pr, ur, ac}
}

func (s *BoardService) CreatePost(title, content, imageURL string, user User) (*Post, error) {
	// business logic here
}
