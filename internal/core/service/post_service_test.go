package service

import (
	"1337b04rd/internal/core/domain"
	"errors"
	"testing"
	"time"
)

// Мок-реализация PostRepository
type mockPostRepo struct {
	InsertPostFn          func(domain.Post) error
	GetRecentPostsFn      func(time.Duration) ([]domain.Post, error)
	GetPostByIDFn         func(string) (domain.Post, error)
	ArchivePostsFn        func(time.Duration) error
	GetArchivedPostsFn    func() ([]domain.Post, error)
	GetArchivedPostByIDFn func(string) (domain.Post, error)
}

func (m *mockPostRepo) InsertPost(p domain.Post) error {
	return m.InsertPostFn(p)
}

func (m *mockPostRepo) GetRecentPosts(d time.Duration) ([]domain.Post, error) {
	return m.GetRecentPostsFn(d)
}

func (m *mockPostRepo) GetPostByID(id string) (domain.Post, error) {
	return m.GetPostByIDFn(id)
}

func (m *mockPostRepo) ArchivePosts(d time.Duration) error {
	return m.ArchivePostsFn(d)
}

func (m *mockPostRepo) GetArchivedPosts() ([]domain.Post, error) {
	return m.GetArchivedPostsFn()
}

func (m *mockPostRepo) GetArchivedPostByID(id string) (domain.Post, error) {
	return m.GetArchivedPostByIDFn(id)
}

func TestInsertPost(t *testing.T) {
	mock := &mockPostRepo{
		InsertPostFn: func(p domain.Post) error {
			if p.ID == "" {
				return errors.New("empty ID")
			}
			return nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	err := s.postrepo.InsertPost(domain.Post{ID: "1", Title: "Test"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestGetRecentPosts(t *testing.T) {
	mock := &mockPostRepo{
		GetRecentPostsFn: func(d time.Duration) ([]domain.Post, error) {
			return []domain.Post{{ID: "1"}, {ID: "2"}}, nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	posts, err := s.GetRecentPosts(5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}

func TestGetPostByID(t *testing.T) {
	mock := &mockPostRepo{
		GetPostByIDFn: func(id string) (domain.Post, error) {
			if id == "not-found" {
				return domain.Post{}, errors.New("not found")
			}
			return domain.Post{ID: id, Title: "Found"}, nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	post, err := s.GetPostByID("123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if post.ID != "123" {
		t.Errorf("expected ID 123, got %s", post.ID)
	}
}

func TestArchivePosts(t *testing.T) {
	mock := &mockPostRepo{
		ArchivePostsFn: func(d time.Duration) error {
			if d == 0 {
				return errors.New("duration zero")
			}
			return nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	err := s.ArchivePosts(60 * time.Minute)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestGetArchivedPosts(t *testing.T) {
	mock := &mockPostRepo{
		GetArchivedPostsFn: func() ([]domain.Post, error) {
			return []domain.Post{
				{ID: "arch1"}, {ID: "arch2"},
			}, nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	posts, err := s.GetArchivedPosts()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}

func TestGetArchivedPostByID(t *testing.T) {
	mock := &mockPostRepo{
		GetArchivedPostByIDFn: func(id string) (domain.Post, error) {
			if id == "missing" {
				return domain.Post{}, errors.New("not found")
			}
			return domain.Post{ID: id}, nil
		},
	}

	s := NewPostService(mock, nil, nil, nil, nil, nil)

	post, err := s.GetArchivedPostByID("arch1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if post.ID != "arch1" {
		t.Errorf("expected ID arch1, got %s", post.ID)
	}
}
