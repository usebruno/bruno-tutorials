package social

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Friendship struct {
	DogID1    string    `json:"dog_id_1"`
	DogID2    string    `json:"dog_id_2"`
	CreatedAt time.Time `json:"created_at"`
}

type Repository interface {
	AddFriend(ctx context.Context, dogID1, dogID2 string) error
	RemoveFriend(ctx context.Context, dogID1, dogID2 string) error
	ListFriends(ctx context.Context, dogID string) ([]string, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) ensureOrdered(id1, id2 string) (string, string) {
	if id1 < id2 {
		return id1, id2
	}
	return id2, id1
}

func (r *SQLiteRepository) AddFriend(ctx context.Context, dogID1, dogID2 string) error {
	if dogID1 == dogID2 {
		return fmt.Errorf("cannot be friends with self")
	}

	// Basic validation that dogs exist
	// In a real microservice these would be separate services, but here we share the DB
	// So we can do a quick check or just rely on FK constraints if enforced.
	// SQLite default doesn't always enforce FK unless enabled. Let's do a quick check.
	// Actually, for simplicity/tutorial, we'll try insert and if FK fails or if we want explicit error:

	// Let's assume we want to validate existence explicitly as per requirements.
	// Helper to check existence
	if !r.dogExists(ctx, dogID1) || !r.dogExists(ctx, dogID2) {
		return fmt.Errorf("one or both dogs do not exist")
	}

	d1, d2 := r.ensureOrdered(dogID1, dogID2)
	query := `INSERT INTO friendships (dog_id_1, dog_id_2, created_at) VALUES (?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, d1, d2, time.Now())
	if err != nil {
		// likely duplicate
		return fmt.Errorf("failed to add friend: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) dogExists(ctx context.Context, id string) bool {
	var exists int
	r.db.QueryRowContext(ctx, "SELECT 1 FROM dogs WHERE id = ?", id).Scan(&exists)
	return exists == 1
}

func (r *SQLiteRepository) RemoveFriend(ctx context.Context, dogID1, dogID2 string) error {
	d1, d2 := r.ensureOrdered(dogID1, dogID2)
	query := `DELETE FROM friendships WHERE dog_id_1 = ? AND dog_id_2 = ?`
	res, err := r.db.ExecContext(ctx, query, d1, d2)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("friendship not found")
	}
	return nil
}

func (r *SQLiteRepository) ListFriends(ctx context.Context, dogID string) ([]string, error) {
	// Union logic: friends where dog is id1 OR id2
	query := `
		SELECT dog_id_2 FROM friendships WHERE dog_id_1 = ?
		UNION
		SELECT dog_id_1 FROM friendships WHERE dog_id_2 = ?
	`
	rows, err := r.db.QueryContext(ctx, query, dogID, dogID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var friends []string
	for rows.Next() {
		var fID string
		if err := rows.Scan(&fID); err != nil {
			return nil, err
		}
		friends = append(friends, fID)
	}
	return friends, nil
}
