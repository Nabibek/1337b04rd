package db

import (
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/core/repository"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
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
	Insert into posts (character_id, name, title, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5, $6)`, post.CharacterID, post.Name, post.Title, post.Content, post.ImageURL, time.Now())
	return err
}

func GetRecentPosts(expireInMinutes time.Duration) ([]repository.Post, error) {
	now := time.Now()
	rows, err := DB.Query(`
        SELECT 
            p.id, 
            p.character_id, 
            p.name, 
            p.title, 
            p.content, 
            p.image_url, 
            p.created_at,
            c.id,
            c.name,
            c.image_url
        FROM posts p
        LEFT JOIN characters c ON p.character_id = c.id
		WHERE created_at > $1
        ORDER BY p.created_at DESC`, now.Add(-expireInMinutes*time.Minute))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []repository.Post
	for rows.Next() {
		var post repository.Post
		var character rickmorty.Character
		err := rows.Scan(
			&post.ID,
			&post.CharacterID,
			&post.Name,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.CreatedAt,
			&character.ID,
			&character.Name,
			&character.Image,
		)
		if err != nil {
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	return posts, nil
}

func GetArchivedPosts() ([]repository.Post, error) {
	rows, err := DB.Query(`
        SELECT 
            p.id, 
            p.character_id, 
            p.name, 
            p.title, 
            p.content, 
            p.image_url, 
            p.created_at,
            c.id,
            c.name,
            c.image_url
        FROM posts p
        LEFT JOIN characters c ON p.character_id = c.id
        WHERE p.is_archived = TRUE
        ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []repository.Post
	for rows.Next() {
		var post repository.Post
		var character rickmorty.Character
		err := rows.Scan(
			&post.ID,
			&post.CharacterID,
			&post.Name,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.CreatedAt,
			&character.ID,
			&character.Name,
			&character.Image,
		)
		if err != nil {
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	return posts, nil
}

func GetArchivedPostByID(id string) (repository.Post, error) {
	row := DB.QueryRow(`
		SELECT 
			p.id, 
			p.character_id, 
			p.name, 
			p.title, 
			p.content, 
			p.image_url, 
			p.created_at,
			c.id,
			c.name,
			c.image_url
		FROM posts p
		LEFT JOIN characters c ON p.character_id = c.id
		WHERE p.id = $1 AND p.is_archived = true
		`, id)

	var post repository.Post
	var character rickmorty.Character

	err := row.Scan(
		&post.ID,
		&post.CharacterID,
		&post.Name,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
		&character.ID,
		&character.Name,
		&character.Image,
	)
	if err != nil {
		return repository.Post{}, err
	}

	post.Character = character
	return post, nil
}

func ArchivePosts(expireInMinutes time.Duration) error {
	thresholdTime := time.Now().Add(-expireInMinutes * time.Minute)

	result, err := DB.Exec(`
		UPDATE posts
		SET is_archived = TRUE
		WHERE created_at < $1 AND is_archived = FALSE
	`, thresholdTime)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("✅ Archived %d old posts", rowsAffected)
	return nil
}

func AddComment(comment repository.Comment) error {
	_, err := DB.Exec(`
	Insert into comments (post_id, character_id, name, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5, $6)`, comment.PostID, comment.CharacterID, comment.Name, comment.Content, comment.ImageURL, time.Now())
	return err
}

func GetComments() ([]repository.Comment, error) {
	rows, err := DB.Query(`SELECT id, post_id, character_id, name, content, image_url, created_at FROM comments`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var Comments []repository.Comment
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

func InsertCharacter(character rickmorty.Character) error {
	_, err := DB.Exec(`INSERT INTO characters (id, name, image_url) VALUES ($1, $2, $3)`,
		character.ID, character.Name, character.Image)
	return err
}

func GetPostByID(id string) (repository.Post, error) {
	row := DB.QueryRow(`
		SELECT 
			p.id, 
			p.character_id, 
			p.name, 
			p.title, 
			p.content, 
			p.image_url, 
			p.created_at,
			c.id,
			c.name,
			c.image_url
		FROM posts p
		LEFT JOIN characters c ON p.character_id = c.id
		WHERE p.id = $1
	`, id)

	var post repository.Post
	var character rickmorty.Character

	err := row.Scan(
		&post.ID,
		&post.CharacterID,
		&post.Name,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
		&character.ID,
		&character.Name,
		&character.Image,
	)
	if err != nil {
		return repository.Post{}, err
	}

	post.Character = character
	return post, nil
}

func GetCommentsForPost(postID string) ([]repository.Comment, error) {
	rows, err := DB.Query(`
		SELECT 
			c.id, 
			c.post_id, 
			c.name, 
			c.content,
			c.image_url,
			c.created_at,
			c.character_id,
			ch.id,
			ch.name,
			ch.image_url
		FROM comments c
		LEFT JOIN characters ch ON c.character_id = ch.id
		WHERE c.post_id = $1
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []repository.Comment

	for rows.Next() {
		var comment repository.Comment
		var character rickmorty.Character

		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.Name,
			&comment.Content,
			&comment.ImageURL,
			&comment.CreatedAt,
			&comment.CharacterID,
			&character.ID,
			&character.Name,
			&character.Image,
		)
		if err != nil {
			return nil, err
		}

		comment.Character = character
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

func InsertSession(session repository.Session) {
	_, err := DB.Exec(`
		INSERT INTO sessions (id, character_id, expires_at) 
		VALUES ($1, $2, $3)
		`, session.ID, session.CharacterID, session.ExpiresAt)
	if err != nil {
		log.Printf("Failed to save session: %v", err)
		return
	}
}

func GetSession(sessionID string) (repository.Session, bool) {
	var session repository.Session
	session.ID = sessionID
	err := DB.QueryRow(`
		SELECT character_id, expires_at 
		FROM sessions 
		WHERE id = $1
	`, sessionID).Scan(&session.CharacterID, &session.ExpiresAt)
	if err != nil {
		return session, false
	}
	return session, true
}
