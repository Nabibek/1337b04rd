package domain

type AvatarClient interface {
	GetRandomCharacter() (*Character, error)
}


type UserRepository interface {
	GetOrCreate(sessionID string) (*User, error)
	UpdateName(sessionID, name string) error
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

type ImageStorage interface {
	UploadImage(filename string, data []byte) (string, error)
	DeleteImage(url string) error
}
