package db

import (
	"1337b04rd/internal/core/domain"
	"log"
	"time"
)

func (r *PostgresRepo) InsertPost(post domain.Post) error {
	_, err := r.db.Exec(`
	Insert into posts (character_id, name, title, content, image_url, created_at) 
		Values ($1, $2, $3, $4, $5, $6)`, post.CharacterID, post.Name, post.Title, post.Content, post.ImageURL, time.Now())
	return err
}

func (r *PostgresRepo) GetRecentPosts(expireInMinutes time.Duration) ([]domain.Post, error) {
	now := time.Now()
	rows, err := r.db.Query(`
        SELECT 
            p.id, 
            p.character_id, 
            p.name, 
            p.title, 
            p.content, 
            p.image_url, 
			p.last_commented_at,
            p.created_at,
            c.id,
            c.name,
            c.image_url
        FROM posts p
        LEFT JOIN characters c ON p.character_id = c.id
		        WHERE (
            (p.last_commented_at IS NOT NULL AND p.last_commented_at > $1)
            OR
            (p.last_commented_at IS NULL AND p.created_at > NOW() - INTERVAL '10 minutes')
        )
        ORDER BY p.created_at DESC`, now.Add(-expireInMinutes*time.Minute))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		var character domain.Character
		err := rows.Scan(
			&post.ID,
			&post.CharacterID,
			&post.Name,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.LastCommentedAt,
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

func (r *PostgresRepo) GetArchivedPosts() ([]domain.Post, error) {
	rows, err := r.db.Query(`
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

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		var character domain.Character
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

func (r *PostgresRepo) GetArchivedPostByID(id string) (domain.Post, error) {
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
		WHERE p.id = $1 AND p.is_archived = true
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

func (r *PostgresRepo) ArchivePosts(expireInMinutes time.Duration) error {
	thresholdTime := time.Now().Add(-expireInMinutes * time.Minute)

	result, err := r.db.Exec(`
		UPDATE posts
		SET is_archived = TRUE
		WHERE (
            (p.last_commented_at IS NOT NULL AND p.last_commented_at > $1)
            OR
            (p.last_commented_at IS NULL AND p.created_at > NOW() - INTERVAL '10 minutes')
        ) AND is_archived = FALSE
	`, thresholdTime)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("✅ Archived %d old posts", rowsAffected)
	return nil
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
			p.last_commented_at,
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
		&post.LastCommentedAt,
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
