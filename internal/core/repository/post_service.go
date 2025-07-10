package repository

import (
	"time"
)

type Post struct {
	ID        string    `json:"id"`
	Name      string
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	ImageURL   string    `json:"file_url"`
	CommentsID  []string 
	CreatedAt time.Time `json:"created_at"`
	IsArchived bool
}


