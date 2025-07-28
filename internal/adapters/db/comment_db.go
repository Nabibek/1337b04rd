package db

import (
	"log"
	"time"

	"1337b04rd/internal/core/domain"
)

func (r *PostgresRepo) InsertCharacter(character domain.Character) error {
	_, err := r.db.Exec(`INSERT INTO characters (id, name, image_url) VALUES ($1, $2, $3)`,
		character.ID, character.Name, character.Image)
	if err != nil {
		log.Printf("[ERROR] InsertCharacter: failed to insert character %s (%s): %v", character.Name, character.ID, err)
		return err
	} else {
		log.Printf("[INFO] InsertCharacter: character %s (%s) inserted successfully", character.Name, character.ID)
	}

	return nil
}

func (r *PostgresRepo) AddComment(comment domain.Comment) error {
	_, err := r.db.Exec(`
		INSERT INTO comments (post_id, parent_id, character_id, name, content, image_url, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		comment.PostID, comment.ParentID, comment.CharacterID, comment.Name, comment.Content, comment.ImageURL, time.Now())
	if err != nil {
		log.Printf("[ERROR] AddComment: failed to insert comment on post %s: %v", comment.PostID, err)
		return err
	}
	log.Printf("[INFO] AddComment: comment added to post %s by %s", comment.PostID, comment.Name)

	_, err = r.db.Exec(`UPDATE posts SET last_commented_at = NOW() WHERE id = $1`, comment.PostID)
	if err != nil {
		log.Printf("[WARN] AddComment: failed to update last_commented_at for post %s: %v", comment.PostID, err)
	} else {
		log.Printf("[INFO] AddComment: last_commented_at updated for post %s", comment.PostID)
	}

	if comment.Name != "" {
		err := r.UpdateUserNameEverywhere(comment.CharacterID, comment.Name)
		if err != nil {
			log.Printf("[ERROR] InsertPost: failed to update name in posts: %v", err)
			return err
		}
	}
	return nil
}

func (r *PostgresRepo) GetCommentsForPost(postID string) ([]domain.Comment, error) {
	log.Printf("[INFO] GetCommentsForPost: fetching comments for post %s", postID)

	rows, err := r.db.Query(`
		SELECT 
			c.id, 
			c.post_id,
			c.parent_id,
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
		log.Printf("[ERROR] GetCommentsForPost: query failed for post %s: %v", postID, err)
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment

	for rows.Next() {
		var comment domain.Comment
		var character domain.Character
		var parentID *string

		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&parentID,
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
			log.Printf("[ERROR] GetCommentsForPost: row scan failed: %v", err)
			return nil, err
		}
		comment.ParentID = parentID
		comment.Character = character
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[ERROR] GetCommentsForPost: rows iteration error: %v", err)
		return nil, err
	}

	log.Printf("[INFO] GetCommentsForPost: fetched %d comments for post %s", len(comments), postID)
	return comments, nil
}
