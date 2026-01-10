package feed

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Post struct {
	PostID    string    `json:"post_id"`
	DogID     string    `json:"dog_id"`
	Content   string    `json:"content"`
	MediaURL  string    `json:"media_url"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type CreatePostParams struct {
	DogID    string `json:"dog_id"`
	Content  string `json:"content"`
	MediaURL string `json:"media_url"`
	Type     string `json:"type"`
}

type Repository interface {
	Create(ctx context.Context, params CreatePostParams) (*Post, error)
	List(ctx context.Context, dogID string, limit, offset int) ([]*Post, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) Create(ctx context.Context, params CreatePostParams) (*Post, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO posts (post_id, dog_id, content, media_url, type, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, id, params.DogID, params.Content, params.MediaURL, params.Type, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return &Post{
		PostID:    id,
		DogID:     params.DogID,
		Content:   params.Content,
		MediaURL:  params.MediaURL,
		Type:      params.Type,
		CreatedAt: now,
	}, nil
}

func (r *SQLiteRepository) List(ctx context.Context, dogID string, limit, offset int) ([]*Post, error) {
	query := `SELECT post_id, dog_id, content, media_url, type, created_at FROM posts WHERE dog_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, dogID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.PostID, &p.DogID, &p.Content, &p.MediaURL, &p.Type, &p.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}
