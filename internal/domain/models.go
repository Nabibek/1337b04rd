package domain











// type S3Storage interface {
// 	Upload(file []byte, filename string) (string, error)
// }

// type AvatarService interface {
// 	GetRandomAvatar() (Avatar, error)
// 	GetRandomUser() (User, error)

// }

// // internal/domain/service.go
// type BoardService struct {
// 	postRepo     PostRepository
// 	userRepo     UserRepository
// 	avatarClient AvatarClient
// }

// type BoardService interface {
// 	CreatePost(post Post) error
// 	AddComment(postID string, comment Comment) error
// 	GetAllPosts() ([]Post, error)
// 	GetArchived() ([]Post, error)
// }

// func NewBoardService(pr PostRepository, ur UserRepository, ac AvatarClient) *BoardService {
// 	return &BoardService{pr, ur, ac}
// }

// func (s *BoardService) CreatePost(title, content, imageURL string, user User) (*Post, error) {
// 	// business logic here
// }
