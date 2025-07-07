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
	Insert into posts (title, content, file_url,created_at) 
		Values ($1, $2, $3, $4)`, post.Title, post.Content, post.FileURL, time.Now())
	return err
}

func Getposts() error {
	rows, err := DB.Query("SELECT id, title, content, file_url, created_at FROM posts")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, title, content, fileURL string
		var createdAt time.Time

		err := rows.Scan(&id, &title, &content, &fileURL, &createdAt)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(id, title, content, fileURL, createdAt)
	}
	return err
}