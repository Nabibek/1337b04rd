package domain

type PostRepository interface {
	Save(post Post) error
	FindByID(id string) (*Post, error)
	FindAll(includeDeleted bool) ([]Post, error)
	FindAllActive() ([]Post, error)
	Delete(id string) error
	AddComment(postID string, comment Comment) error
}

type UserRepository interface {
	GetOrCreate(sessionID string) (*User, error)
	UpdateName(sessionID, name string) error
}

type ImageStorage interface {
	UploadImage(filename string, data []byte) (string, error)
	DeleteImage(url string) error
}