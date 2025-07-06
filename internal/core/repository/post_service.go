package repository

import (
	"time"
)

type Post struct {
	ID        string    `json:"id"`
	Name      string
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	FileURL   string    `json:"file_url"`
	CreatedAt time.Time `json:"created_at"`
	UserID    string
	CommentsID  []string 
	IsArchived bool
}


