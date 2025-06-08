package domain

import (
	"context"
	"time"
)

type Archiver struct {
	postRepo PostRepository
	interval time.Duration
}

func NewArchiver(pr PostRepository, interval time.Duration) *Archiver {
	return &Archiver{
		postRepo: pr,
		interval: interval,
	}
}

func (a *Archiver) Run(ctx context.Context) {
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.archivePosts()
		case <-ctx.Done():
			return
		}
	}
}

func (a *Archiver) archivePosts() {
	posts, err := a.postRepo.FindAllActive()
	if err != nil {
		return
	}

	now := time.Now()

	for _, post := range posts {
		if len(post.Comments) == 0 {
			if now.Sub(post.CreatedAt) > 10*time.Minute {
				a.postRepo.Delete(post.ID)
			}
		} else {
			lastActivity := post.CreatedAt
			for _, c := range post.Comments {
				if c.CreatedAt.After(lastActivity) {
					lastActivity = c.CreatedAt
				}
			}

			if now.Sub(lastActivity) > 15*time.Minute {
				a.postRepo.Delete(post.ID)
			}
		}
	}
}
