package db

import (
	"fmt"
	"time"

	"1337b04rd/internal/core/domain"
)

func (r *PostgresRepo) InsertCharacter(character domain.Character) error {
	_, err := r.db.Exec(`INSERT INTO characters (id, name, image_url) VALUES ($1, $2, $3)`,
		character.ID, character.Name, character.Image)
	if err != nil {
		msg := fmt.Sprintf("InsertCharacter: failed to insert character %s (%v): %v", character.Name, character.ID, err)
		r.logger.Error(msg)
		return err
	} else {
		msg := fmt.Sprintf("InsertCharacter: character %s (%v) inserted successfully", character.Name, character.ID)
		r.logger.Info(msg)
	}

	return nil
}

func (r *PostgresRepo) AddComment(comment domain.Comment) error {
	_, err := r.db.Exec(`
		INSERT INTO comments (post_id, parent_id, character_id, name, content, image_url, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		comment.PostID, comment.ParentID, comment.CharacterID, comment.Name, comment.Content, comment.ImageURL, time.Now())
	if err != nil {
		msg := fmt.Sprintf("AddComment: failed to insert comment on post %s: %v", comment.PostID, err)
		r.logger.Error(msg)
		return err
	}
	msg := fmt.Sprintf("AddComment: comment added to post %s by %s", comment.PostID, comment.Name)
	r.logger.Info(msg)

	_, err = r.db.Exec(`UPDATE posts SET last_commented_at = NOW() WHERE id = $1`, comment.PostID)
	if err != nil {
		msg := fmt.Sprintf("AddComment: failed to update last_commented_at for post %s: %v", comment.PostID, err)
		r.logger.Warn(msg)
	} else {
		msg := fmt.Sprintf("AddComment: last_commented_at updated for post %s", comment.PostID)
		r.logger.Info(msg)
	}

	if comment.Name != "" {
		err := r.UpdateUserNameEverywhere(comment.CharacterID, comment.Name)
		if err != nil {
			msg := fmt.Sprintf("InsertPost: failed to update name in posts: %v", err)
			r.logger.Error(msg)
			return err
		}
	}
	return nil
}

func (r *PostgresRepo) GetCommentsForPost(postID string) ([]domain.Comment, error) {
	msg := fmt.Sprintf("GetCommentsForPost: fetching comments for post %s", postID)
	r.logger.Info(msg)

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
		msg := fmt.Sprintf("GetCommentsForPost: query failed for post %s: %v", postID, err)
		r.logger.Error(msg)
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
			msg := fmt.Sprintf("GetCommentsForPost: row scan failed: %v", err)
			r.logger.Error(msg)
			return nil, err
		}
		comment.ParentID = parentID
		comment.Character = character
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		msg := fmt.Sprintf("GetCommentsForPost: rows iteration error: %v", err)
		r.logger.Error(msg)
		return nil, err
	}

	msg = fmt.Sprintf("GetCommentsForPost: fetched %d comments for post %s", len(comments), postID)
	r.logger.Info(msg)

	return comments, nil
}
