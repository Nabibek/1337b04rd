package postgres

import (
	"database/sql"

	"internal/domain"
)

type PostgresPostRepository struct {
	db *sql.DB
}

func NewPostgresPostRepository(db *sql.DB) *PostgresPostRepository {
	return &PostgresPostRepository{db: db}
}

func (r *PostgresPostRepository) Save(post domain.Post) error {
	_, err := r.db.Exec(`
		INSERT INTO posts (id, title, content, image_url, user_session_id, user_name, user_avatar_url, created_at, is_deleted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, post.ID, post.Title, post.Content, post.ImageURL, post.User.SessionID, post.User.Name, post.User.AvatarURL, post.CreatedAt, post.IsDeleted)
	return err
}

func (r *PostgresPostRepository) FindByID(id string) (*domain.Post, error) {
	row := r.db.QueryRow(`
		SELECT id, title, content, image_url, user_session_id, user_name, user_avatar_url, created_at, is_deleted
		FROM posts
		WHERE id = $1
	`, id)

	var post domain.Post
	err := row.Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.User.SessionID,
		&post.User.Name,
		&post.User.AvatarURL,
		&post.CreatedAt,
		&post.IsDeleted,
	)
	if err != nil {
		return nil, err
	}

	comments, err := r.getComments(post.ID)
	if err != nil {
		return nil, err
	}
	post.Comments = comments

	return &post, nil
}

func (r *PostgresPostRepository) FindAll(includeDeleted bool) ([]domain.Post, error) {
	query := `
		SELECT id, title, content, image_url, user_session_id, user_name, user_avatar_url, created_at, is_deleted
		FROM posts
	`
	if !includeDeleted {
		query += " WHERE is_deleted = false"
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.User.SessionID,
			&post.User.Name,
			&post.User.AvatarURL,
			&post.CreatedAt,
			&post.IsDeleted,
		)
		if err != nil {
			return nil, err
		}

		comments, err := r.getComments(post.ID)
		if err != nil {
			return nil, err
		}
		post.Comments = comments

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostgresPostRepository) FindAllActive() ([]domain.Post, error) {
	return r.FindAll(false)
}

func (r *PostgresPostRepository) Delete(id string) error {
	_, err := r.db.Exec(`
		UPDATE posts
		SET is_deleted = true
		WHERE id = $1
	`, id)
	return err
}

func (r *PostgresPostRepository) AddComment(postID string, comment domain.Comment) error {
	_, err := r.db.Exec(`
		INSERT INTO comments (id, post_id, parent_id, content, user_session_id, user_name, user_avatar_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, comment.ID, comment.PostID, comment.ParentID, comment.Content,
		comment.User.SessionID, comment.User.Name, comment.User.AvatarURL, comment.CreatedAt)
	return err
}

func (r *PostgresPostRepository) getComments(postID string) ([]domain.Comment, error) {
	rows, err := r.db.Query(`
		SELECT id, post_id, parent_id, content, user_session_id, user_name, user_avatar_url, created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var comment domain.Comment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.ParentID,
			&comment.Content,
			&comment.User.SessionID,
			&comment.User.Name,
			&comment.User.AvatarURL,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}
