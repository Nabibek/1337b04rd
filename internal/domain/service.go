package domain

import (
	"errors"
	"time"
)

type BoardService struct {
	postRepo     PostRepository
	userRepo     UserRepository
	avatarClient AvatarClient
	imageStorage ImageStorage
}

func NewBoardService(pr PostRepository, ur UserRepository, ac AvatarClient, is ImageStorage) *BoardService {
	return &BoardService{
		postRepo:     pr,
		userRepo:     ur,
		avatarClient: ac,
		imageStorage: is,
	}
}

func (s *BoardService) CreatePost(title, content string, imageData []byte, user User) (*Post, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}

	var imageURL string
	var err error
	if len(imageData) > 0 {
		imageURL, err = s.imageStorage.UploadImage(generateImageName(), imageData)
		if err != nil {
			return nil, err
		}
	}

	post := Post{
		ID:        generateID(),
		Title:     title,
		Content:   content,
		ImageURL:  imageURL,
		User:      user,
		CreatedAt: time.Now(),
	}

	if err := s.postRepo.Save(post); err != nil {
		return nil, err
	}

	return &post, nil
}

func (s *BoardService) AddComment(postID, parentID, content string, user User) (*Comment, error) {
	post, err := s.postRepo.FindByID(postID)
	if err != nil {
		return nil, err
	}

	if post.IsDeleted {
		return nil, errors.New("cannot comment on deleted post")
	}

	comment := Comment{
		ID:        generateID(),
		PostID:    postID,
		ParentID:  parentID,
		Content:   content,
		User:      user,
		CreatedAt: time.Now(),
	}

	if err := s.postRepo.AddComment(postID, comment); err != nil {
		return nil, err
	}

	return &comment, nil
}

func (s *BoardService) GetOrCreateUser(sessionID string) (*User, error) {
	user, err := s.userRepo.GetOrCreate(sessionID)
	if err != nil {
		return nil, err
	}

	if user.AvatarURL == "" {
		char, err := s.avatarClient.GetRandomCharacter()
		if err != nil {
			return nil, err
		}
		user.Name = char.Name
		user.AvatarURL = char.Image
	}

	return user, nil
}

func (s *BoardService) UpdateUserName(sessionID, name string) error {
	return s.userRepo.UpdateName(sessionID, name)
}

func (s *BoardService) GetPost(id string) (*Post, error) {
	return s.postRepo.FindByID(id)
}

func (s *BoardService) GetCatalog() ([]Post, error) {
	return s.postRepo.FindAllActive()
}

func (s *BoardService) GetArchive() ([]Post, error) {
	return s.postRepo.FindAll(true)
}

// Helper functions
func generateID() string {
	// Implement a proper ID generation
	return "id-" + randomString(10)
}

func generateImageName() string {
	return "img-" + randomString(8) + ".jpg"
}

func randomString(n int) string {
	// Implement proper random string generation
	return "random"
}