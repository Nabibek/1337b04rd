package domain

import (
	"time"
)





type Character struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

type Archiver struct {
	postRepo PostRepository
	interval time.Duration
}

type BoardService struct {
	postRepo     PostRepository
	userRepo     UserRepository
	avatarClient AvatarClient
	imageStorage ImageStorage
}