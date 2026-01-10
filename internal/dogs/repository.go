package dogs

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, params CreateDogParams) (*Dog, error)
	Get(ctx context.Context, id string) (*Dog, error)
	Update(ctx context.Context, id string, params UpdateDogParams) (*Dog, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, ownerID string, nameFilter string) ([]*Dog, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) Create(ctx context.Context, params CreateDogParams) (*Dog, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO dogs (id, name, breed, owner_id, birthdate, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, id, params.Name, params.Breed, params.OwnerID, params.Birthdate, params.Notes, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create dog: %w", err)
	}

	return r.Get(ctx, id)
}

func (r *SQLiteRepository) Get(ctx context.Context, id string) (*Dog, error) {
	query := `SELECT id, name, breed, owner_id, birthdate, notes, created_at, updated_at FROM dogs WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var d Dog
	err := row.Scan(&d.ID, &d.Name, &d.Breed, &d.OwnerID, &d.Birthdate, &d.Notes, &d.CreatedAt, &d.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("dog not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get dog: %w", err)
	}
	return &d, nil
}

func (r *SQLiteRepository) Update(ctx context.Context, id string, params UpdateDogParams) (*Dog, error) {
	d, err := r.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// Apply partial updates
	if params.Name != nil {
		d.Name = *params.Name
	}
	if params.Breed != nil {
		d.Breed = *params.Breed
	}
	if params.OwnerID != nil {
		d.OwnerID = *params.OwnerID
	}
	if params.Birthdate != nil {
		d.Birthdate = *params.Birthdate
	}
	if params.Notes != nil {
		d.Notes = *params.Notes
	}
	d.UpdatedAt = time.Now()

	query := `
		UPDATE dogs SET name = ?, breed = ?, owner_id = ?, birthdate = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`
	_, err = r.db.ExecContext(ctx, query, d.Name, d.Breed, d.OwnerID, d.Birthdate, d.Notes, d.UpdatedAt, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update dog: %w", err)
	}

	return d, nil
}

func (r *SQLiteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM dogs WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete dog: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) List(ctx context.Context, ownerID string, nameFilter string) ([]*Dog, error) {
	query := `SELECT id, name, breed, owner_id, birthdate, notes, created_at, updated_at FROM dogs WHERE 1=1`
	var args []interface{}

	if ownerID != "" {
		query += " AND owner_id = ?"
		args = append(args, ownerID)
	}
	if nameFilter != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+nameFilter+"%")
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list dogs: %w", err)
	}
	defer rows.Close()

	var dogs []*Dog
	for rows.Next() {
		var d Dog
		if err := rows.Scan(&d.ID, &d.Name, &d.Breed, &d.OwnerID, &d.Birthdate, &d.Notes, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		dogs = append(dogs, &d)
	}
	return dogs, nil
}
