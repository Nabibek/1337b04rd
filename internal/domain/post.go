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

type PostRepository interface {
	CreatePost(post Post) error
	GetActivePosts() ([]Post, error)
	GetPostByID(id string) (Post, error)
	SaveComment(comment Comment) error
	GetCommentsByPostID(postID string) ([]Comment, error)
	DeleteExpiredPosts() error
	ArchivePost(id string) error
	GetArchivedPosts() ([]Post, error)
	GetPostsToArchive() ([]Post, error) // for background cleanup
}