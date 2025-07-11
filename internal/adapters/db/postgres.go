package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"1337b04rd/internal/core/repository"
	"time"

	_ "github.com/lib/pq" // Blank import registers the driver
)

var DB *sql.DB

func InitDB() *sql.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME") // assign values from env file

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)
	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal(err)
	}

	// Ping to test connection
	err = DB.Ping()
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	fmt.Println("Successfully connected!")
	return DB
}

func InsertPost(post repository.Post) error {
	_, err := DB.Exec(`
	Insert into posts (name, title, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5)`, post.Name, post.Title, post.Content, post.ImageURL, time.Now())
	return err
}

func Getposts() ([]repository.Post, error) {
	rows, err := DB.Query("SELECT id, name, title, content, image_url, created_at FROM posts")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var Posts[] repository.Post
	var Post repository.Post

	for rows.Next() {
		err := rows.Scan(&Post.ID, &Post.Name, &Post.Title, &Post.Content, &Post.ImageURL, &Post.CreatedAt)
		if err != nil {
			log.Fatal(err)
		}
		Posts = append(Posts, Post)
	}
	return Posts, err
}

func AddComment(comment repository.Comment) error{
	_, err := DB.Exec(`
	Insert into posts (post_id, character_id, name, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5, $6)`,comment.PostID, comment.CharacterID, comment.Name, comment.Content, comment.ImageURL, time.Now())
	return err
}

func GetComments() ([]repository.Comment, error) {
	rows, err := DB.Query("SELECT id, post_id, character_id, name, content, image_url, created_at FROM comments")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var Comments[] repository.Comment
	var Comment repository.Comment

	for rows.Next() {
		err := rows.Scan(&Comment.PostID, &Comment.CharacterID, &Comment.Name, &Comment.Content, &Comment.ImageURL, &Comment.CreatedAt)
		if err != nil {
			log.Fatal(err)
		}
		Comments = append(Comments, Comment)
	}
	return Comments, err
}