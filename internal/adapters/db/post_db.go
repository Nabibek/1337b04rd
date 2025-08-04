package db

import (
	"1337b04rd/internal/core/domain"
	"fmt"
	"time"
)

func (r *PostgresRepo) InsertPost(post domain.Post) error {
	// Вставляем новый пост
	_, err := r.db.Exec(`
		INSERT INTO posts (character_id, name, title, content, image_url, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		post.CharacterID, post.Name, post.Title, post.Content, post.ImageURL, time.Now())
	if err != nil {
		errmsg := fmt.Sprintf("[ERROR] InsertPost: failed to insert post by %s: %v", post.Name, err)
		r.logger.Error(errmsg)
		return err
	}

	// Если имя пользователя было введено, обновляем имя во всех постах пользователя
	if post.Name != "" {
		err := r.UpdateUserNameEverywhere(post.CharacterID, post.Name)
		if err != nil {
			errmsg := fmt.Sprintf("[ERROR] InsertPost: failed to update name in posts: %v", err)
			r.logger.Error(errmsg)
			return err
		}
	}

	errmsg := fmt.Sprintf("[INFO] InsertPost: post inserted successfully by %s", post.Name)
	r.logger.Info(errmsg)
	return nil
}

func (r *PostgresRepo) GetRecentPosts(expireInMinutes time.Duration) ([]domain.Post, error) {
	now := time.Now().Add(-expireInMinutes * time.Minute)
	msg := fmt.Sprintf("[INFO] GetRecentPosts: fetching posts newer than %v", now)
	r.logger.Info(msg)

	rows, err := r.db.Query(`
        SELECT 
            p.id, p.character_id, p.name, p.title, p.content, p.image_url, 
            p.last_commented_at, p.created_at,
            c.id, c.name, c.image_url
        FROM posts p
        LEFT JOIN characters c ON p.character_id = c.id
        WHERE (
            (p.last_commented_at IS NOT NULL AND p.last_commented_at > $1)
            OR
            (p.last_commented_at IS NULL AND p.created_at > NOW() - INTERVAL '10 minutes')
        )
        ORDER BY p.created_at DESC`, now.Add(-expireInMinutes*time.Minute))
	if err != nil {
		msg := fmt.Sprintf("[ERROR] GetRecentPosts: query failed: %v", err)
		r.logger.Error(msg)
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		var character domain.Character

		err := rows.Scan(
			&post.ID, &post.CharacterID, &post.Name, &post.Title, &post.Content,
			&post.ImageURL, &post.LastCommentedAt, &post.CreatedAt,
			&character.ID, &character.Name, &character.Image,
		)
		if err != nil {
			msg := fmt.Sprintf("[ERROR] GetRecentPosts: failed to scan row: %v", err)
			r.logger.Error(msg)
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	msg = fmt.Sprintf("[INFO] GetRecentPosts: fetched %d posts", len(posts))
	r.logger.Info(msg)
	return posts, nil
}

func (r *PostgresRepo) GetArchivedPosts() ([]domain.Post, error) {
	msg := fmt.Sprintf("[INFO] GetArchivedPosts: fetching archived posts")
	r.logger.Info(msg)

	rows, err := r.db.Query(`
        SELECT 
            p.id, p.character_id, p.name, p.title, p.content, p.image_url, 
            p.created_at,
            c.id, c.name, c.image_url
        FROM posts p
        LEFT JOIN characters c ON p.character_id = c.id
        WHERE p.is_archived = TRUE
        ORDER BY p.created_at DESC`)
	if err != nil {
		msg := fmt.Sprintf("[ERROR] GetArchivedPosts: query failed: %v", err)
		r.logger.Error(msg)
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		var character domain.Character

		err := rows.Scan(
			&post.ID, &post.CharacterID, &post.Name, &post.Title, &post.Content,
			&post.ImageURL, &post.CreatedAt,
			&character.ID, &character.Name, &character.Image,
		)
		if err != nil {
			msg := fmt.Sprintf("[ERROR] GetArchivedPosts: scan failed: %v", err)
			r.logger.Error(msg)
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	msg = fmt.Sprintf("[INFO] GetArchivedPosts: fetched %d archived posts", len(posts))
	r.logger.Info(msg)
	return posts, nil
}

func (r *PostgresRepo) GetArchivedPostByID(id string) (domain.Post, error) {
	msg := fmt.Sprintf("[INFO] GetArchivedPostByID: fetching archived post by ID %s", id)
	r.logger.Info(msg)

	row := r.db.QueryRow(`
		SELECT 
			p.id, p.character_id, p.name, p.title, p.content, p.image_url, 
			p.created_at,
			c.id, c.name, c.image_url
		FROM posts p
		LEFT JOIN characters c ON p.character_id = c.id
		WHERE p.id = $1 AND p.is_archived = true
	`, id)

	var post domain.Post
	var character domain.Character

	err := row.Scan(
		&post.ID, &post.CharacterID, &post.Name, &post.Title, &post.Content,
		&post.ImageURL, &post.CreatedAt,
		&character.ID, &character.Name, &character.Image,
	)
	if err != nil {
		msg := fmt.Sprintf("[WARN] GetArchivedPostByID: post with ID %s not found: %v", id, err)
		r.logger.Warn(msg)
		return domain.Post{}, err
	}

	post.Character = character
	msg = fmt.Sprintf("[INFO] GetArchivedPostByID: found archived post %s", post.ID)
	r.logger.Info(msg)
	return post, nil
}

func (r *PostgresRepo) ArchivePosts(expireInMinutes time.Duration) error {
	thresholdTime := time.Now().Add(-expireInMinutes * time.Minute)
	time2 := time.Now().Add(-10 * time.Minute)
	msg := fmt.Sprintf("[INFO] ArchivePosts: archiving posts older than %v", thresholdTime)
	r.logger.Info(msg)
	result, err := r.db.Exec(`
		UPDATE posts
		SET is_archived = TRUE
		WHERE (
			(last_commented_at IS NOT NULL AND last_commented_at < $1)
			OR
			(last_commented_at IS NULL AND created_at < $2)
		) AND is_archived = FALSE
	`, thresholdTime, time2)
	if err != nil {
		msg := fmt.Sprintf("[ERROR] ArchivePosts: failed to archive: %v", err)
		r.logger.Error(msg)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	msg = fmt.Sprintf("[INFO] ArchivePosts: ✅ Archived %d posts", rowsAffected)
	r.logger.Info(msg)
	return nil
}

func (r *PostgresRepo) GetPostByID(id string) (domain.Post, error) {
	msg := fmt.Sprintf("[INFO] GetPostByID: fetching post by ID %s", id)
	r.logger.Info(msg)
	row := r.db.QueryRow(`
		SELECT 
			p.id, p.character_id, p.name, p.title, p.content, p.image_url, 
			p.created_at, p.last_commented_at,
			c.id, c.name, c.image_url
		FROM posts p
		LEFT JOIN characters c ON p.character_id = c.id
		WHERE p.id = $1
	`, id)

	var post domain.Post
	var character domain.Character

	err := row.Scan(
		&post.ID, &post.CharacterID, &post.Name, &post.Title, &post.Content,
		&post.ImageURL, &post.CreatedAt, &post.LastCommentedAt,
		&character.ID, &character.Name, &character.Image,
	)
	if err != nil {
		msg := fmt.Sprintf("[WARN] GetPostByID: post %s not found: %v", id, err)
		r.logger.Warn(msg)
		return domain.Post{}, err
	}

	post.Character = character
	msg = fmt.Sprintf("[INFO] GetPostByID: found post %s", post.ID)
	r.logger.Info(msg)
	return post, nil
}

func (r *PostgresRepo) UpdateUserNameEverywhere(characterID int, newName string) error {
	// Начинаем транзакцию, чтобы обновить имя в обеих таблицах
	tx, err := r.db.Begin()
	if err != nil {
		msg := fmt.Sprintf("[ERROR] UpdateUserNameEverywhere: failed to begin transaction: %v", err)
		r.logger.Error(msg)
		return err
	}

	// Отменяем транзакцию в случае ошибки
	defer tx.Rollback()

	// Обновляем имя пользователя в таблице posts
	_, err = tx.Exec(`
		UPDATE posts 
		SET name = $1 
		WHERE character_id = $2
	`, newName, characterID)
	if err != nil {
		msg := fmt.Sprintf("[ERROR] UpdateUserNameEverywhere: failed to update name in posts for character ID %d: %v", characterID, err)
		r.logger.Error(msg)
		return err
	}

	// Обновляем имя пользователя в таблице comments
	_, err = tx.Exec(`
		UPDATE comments 
		SET name = $1 
		WHERE character_id = $2
	`, newName, characterID)
	if err != nil {
		msg := fmt.Sprintf("[ERROR] UpdateUserNameEverywhere: failed to update name in comments for character ID %d: %v", characterID, err)
		r.logger.Error(msg)
		return err
	}

	// Коммитим транзакцию
	if err := tx.Commit(); err != nil {
		msg := fmt.Sprintf("[ERROR] UpdateUserNameEverywhere: failed to commit transaction: %v", err)
		r.logger.Error(msg)
		return err
	}

	msg := fmt.Sprintf("[INFO] UpdateUserNameEverywhere: successfully updated name to %s for all posts and comments of character ID %d", newName, characterID)
	r.logger.Info(msg)
	return nil
}
