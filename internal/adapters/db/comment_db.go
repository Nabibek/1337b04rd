package db

import (
	"1337b04rd/internal/core/domain"
	"log"
	"time"
)

func (r *PostgresRepo) AddComment(comment domain.Comment) error {
	_, err := r.db.Exec(`
	Insert into comments (post_id, character_id, name, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5, $6)`, comment.PostID, comment.CharacterID, comment.Name, comment.Content, comment.ImageURL, time.Now())
	return err
}

func (r *PostgresRepo) GetComments() ([]domain.Comment, error) {
	rows, err := r.db.Query(`SELECT id, post_id, character_id, name, content, image_url, created_at FROM comments`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var Comments []domain.Comment
	var Comment domain.Comment

	for rows.Next() {
		err := rows.Scan(&Comment.PostID, &Comment.CharacterID, &Comment.Name, &Comment.Content, &Comment.ImageURL, &Comment.CreatedAt)
		if err != nil {
			log.Fatal(err)
		}
		Comments = append(Comments, Comment)
	}
	return Comments, err
}

func (r *PostgresRepo) InsertCharacter(character domain.Character) error {
	_, err := r.db.Exec(`INSERT INTO characters (id, name, image_url) VALUES ($1, $2, $3)`,
		character.ID, character.Name, character.Image)
	return err
}

func (r *PostgresRepo) GetPostByID(id string) (domain.Post, error) {
	row := r.db.QueryRow(`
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

	var post domain.Post
	var character domain.Character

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
		return domain.Post{}, err
	}

	post.Character = character
	return post, nil
}

func (r *PostgresRepo) GetCommentsForPost(postID string) ([]domain.Comment, error) {
	rows, err := r.db.Query(`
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

	var comments []domain.Comment

	for rows.Next() {
		var comment domain.Comment
		var character domain.Character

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
