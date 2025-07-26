package db

import (
	"1337b04rd/internal/core/domain"
	"database/sql"
	"testing"
)

// Мок результата выполнения Exec
type MockResult struct{}

func (m *MockResult) LastInsertId() (int64, error) { return 0, nil }
func (m *MockResult) RowsAffected() (int64, error) { return 1, nil }

// Мок базы с реализацией нужных методов
// MockDB - структура, мокирующая DBExecutor
type MockDB struct {
	ExecFunc     func(query string, args ...interface{}) (sql.Result, error)
	QueryFunc    func(query string, args ...interface{}) (*sql.Rows, error)
	QueryRowFunc func(query string, args ...interface{}) *sql.Row
}

// Exec - реализация метода Exec
func (m *MockDB) Exec(query string, args ...interface{}) (sql.Result, error) {
	return m.ExecFunc(query, args...)
}

// Query - реализация метода Query
func (m *MockDB) Query(query string, args ...interface{}) (*sql.Rows, error) {
	if m.QueryFunc != nil {
		return m.QueryFunc(query, args...)
	}
	return nil, nil
}

// QueryRow - реализация метода QueryRow
func (m *MockDB) QueryRow(query string, args ...interface{}) *sql.Row {
	if m.QueryRowFunc != nil {
		return m.QueryRowFunc(query, args...)
	}
	return nil
}

// В PostgresRepo у тебя поле db типа *sql.DB
// Чтобы тестировать, мы создадим аналог с интерфейсом

func TestInsertPost(t *testing.T) {
	mockDB := &MockDB{
		ExecFunc: func(query string, args ...interface{}) (sql.Result, error) {
			// Можно проверить query и args тут, если нужно
			if query == "" {
				t.Error("Empty query")
			}
			return &MockResult{}, nil
		},
	}

	repo := PostgresRepo{db: mockDB}

	post := domain.Post{
		CharacterID: 1,
		Name:        "TestName",
		Title:       "TestTitle",
		Content:     "TestContent",
		ImageURL:    "image.jpg",
	}

	err := repo.InsertPost(post)
	if err != nil {
		t.Fatalf("InsertPost failed: %v", err)
	}
}

func TestArchivePosts(t *testing.T) {
	mockDB := &MockDB{
		ExecFunc: func(query string, args ...interface{}) (sql.Result, error) {
			// Можно проверить query и args тут, если нужно
			return &MockResult{}, nil
		},
	}

	repo := PostgresRepo{db: mockDB}

	err := repo.ArchivePosts(10)
	if err != nil {
		t.Fatalf("ArchivePosts failed: %v", err)
	}
}
