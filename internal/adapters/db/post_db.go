package db

import (
	"1337b04rd/internal/core/domain"
	"log"
	"time"
)

func (r *PostgresRepo) InsertPost(post domain.Post) error {
	// Вставляем новый пост
	_, err := r.db.Exec(`
		INSERT INTO posts (character_id, name, title, content, image_url, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		post.CharacterID, post.Name, post.Title, post.Content, post.ImageURL, time.Now())
	if err != nil {
		log.Printf("[ERROR] InsertPost: failed to insert post by %s: %v", post.Name, err)
		return err
	}

	// Если имя пользователя было введено, обновляем имя во всех постах пользователя
	if post.Name != "" {
		err := r.UpdateUserNameEverywhere(post.CharacterID, post.Name)
		if err != nil {
			log.Printf("[ERROR] InsertPost: failed to update name in posts: %v", err)
			return err
		}
	}

	log.Printf("[INFO] InsertPost: post inserted successfully by %s", post.Name)
	return nil
}

func (r *PostgresRepo) GetRecentPosts(expireInMinutes time.Duration) ([]domain.Post, error) {
	now := time.Now().Add(-expireInMinutes * time.Minute)
	log.Printf("[INFO] GetRecentPosts: fetching posts newer than %v", now)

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
		log.Printf("[ERROR] GetRecentPosts: query failed: %v", err)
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
			log.Printf("[ERROR] GetRecentPosts: failed to scan row: %v", err)
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	log.Printf("[INFO] GetRecentPosts: fetched %d posts", len(posts))
	return posts, nil
}

func (r *PostgresRepo) GetArchivedPosts() ([]domain.Post, error) {
	log.Println("[INFO] GetArchivedPosts: fetching archived posts")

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
		log.Printf("[ERROR] GetArchivedPosts: query failed: %v", err)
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
			log.Printf("[ERROR] GetArchivedPosts: scan failed: %v", err)
			return nil, err
		}
		post.Character = character
		posts = append(posts, post)
	}
	log.Printf("[INFO] GetArchivedPosts: fetched %d archived posts", len(posts))
	return posts, nil
}

func (r *PostgresRepo) GetArchivedPostByID(id string) (domain.Post, error) {
	log.Printf("[INFO] GetArchivedPostByID: fetching archived post by ID %s", id)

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
		log.Printf("[WARN] GetArchivedPostByID: post with ID %s not found: %v", id, err)
		return domain.Post{}, err
	}

	post.Character = character
	log.Printf("[INFO] GetArchivedPostByID: found archived post %s", post.ID)
	return post, nil
}

func (r *PostgresRepo) ArchivePosts(expireInMinutes time.Duration) error {
	thresholdTime := time.Now().Add(-expireInMinutes * time.Minute)
	time2 := time.Now().Add(-10 * time.Minute)
	log.Printf("[INFO] ArchivePosts: archiving posts older than %v", thresholdTime)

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
		log.Printf("[ERROR] ArchivePosts: failed to archive: %v", err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("[INFO] ArchivePosts: ✅ Archived %d posts", rowsAffected)
	return nil
}

func (r *PostgresRepo) GetPostByID(id string) (domain.Post, error) {
	log.Printf("[INFO] GetPostByID: fetching post by ID %s", id)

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
		log.Printf("[WARN] GetPostByID: post %s not found: %v", id, err)
		return domain.Post{}, err
	}

	post.Character = character
	log.Printf("[INFO] GetPostByID: found post %s", post.ID)
	return post, nil
}

func (r *PostgresRepo) UpdateUserNameEverywhere(characterID int, newName string) error {
	// Начинаем транзакцию, чтобы обновить имя в обеих таблицах
	tx, err := r.db.Begin()
	if err != nil {
		log.Printf("[ERROR] UpdateUserNameEverywhere: failed to begin transaction: %v", err)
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
		log.Printf("[ERROR] UpdateUserNameEverywhere: failed to update name in posts for character ID %d: %v", characterID, err)
		return err
	}

	// Обновляем имя пользователя в таблице comments
	_, err = tx.Exec(`
		UPDATE comments 
		SET name = $1 
		WHERE character_id = $2
	`, newName, characterID)
	if err != nil {
		log.Printf("[ERROR] UpdateUserNameEverywhere: failed to update name in comments for character ID %d: %v", characterID, err)
		return err
	}

	// Коммитим транзакцию
	if err := tx.Commit(); err != nil {
		log.Printf("[ERROR] UpdateUserNameEverywhere: failed to commit transaction: %v", err)
		return err
	}

	log.Printf("[INFO] UpdateUserNameEverywhere: successfully updated name to %s for all posts and comments of character ID %d", newName, characterID)
	return nil
}
