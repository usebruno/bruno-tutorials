package attendance

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Stay struct {
	StayID     string     `json:"stay_id"`
	DogID      string     `json:"dog_id"`
	CheckInAt  time.Time  `json:"check_in_at"`
	CheckOutAt *time.Time `json:"check_out_at,omitempty"`
	Status     string     `json:"status"`
	Notes      string     `json:"notes"`
}

type CheckInParams struct {
	DogID string `json:"dog_id"`
	Notes string `json:"notes"`
}

type CheckOutParams struct {
	StayID string `json:"stay_id"`
}

type Repository interface {
	CheckIn(ctx context.Context, params CheckInParams) (*Stay, error)
	CheckOut(ctx context.Context, stayID string) (*Stay, error)
	ListDogStays(ctx context.Context, dogID string) ([]*Stay, error)
	ListCurrentStays(ctx context.Context) ([]*Stay, error)
	GetOpenStay(ctx context.Context, dogID string) (*Stay, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) GetOpenStay(ctx context.Context, dogID string) (*Stay, error) {
	query := `SELECT stay_id, dog_id, check_in_at, check_out_at, status, notes FROM stays WHERE dog_id = ? AND status = 'CHECKED_IN'`
	row := r.db.QueryRowContext(ctx, query, dogID)

	var s Stay
	// check_out_at is nullable
	var checkOutAt sql.NullTime

	err := row.Scan(&s.StayID, &s.DogID, &s.CheckInAt, &checkOutAt, &s.Status, &s.Notes)
	if err == sql.ErrNoRows {
		return nil, nil // No open stay
	}
	if err != nil {
		return nil, err
	}
	if checkOutAt.Valid {
		s.CheckOutAt = &checkOutAt.Time
	}
	return &s, nil
}

func (r *SQLiteRepository) CheckIn(ctx context.Context, params CheckInParams) (*Stay, error) {
	// Transaction handling could be better but keeping it simple for now
	// Ideally should check for open stay inside transaction

	existing, err := r.GetOpenStay(ctx, params.DogID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("dog already checked in with stay_id: %s", existing.StayID)
	}

	id := uuid.New().String()
	now := time.Now()
	status := "CHECKED_IN"

	query := `
		INSERT INTO stays (stay_id, dog_id, check_in_at, status, notes)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err = r.db.ExecContext(ctx, query, id, params.DogID, now, status, params.Notes)
	if err != nil {
		return nil, fmt.Errorf("failed to check in: %w", err)
	}

	return &Stay{
		StayID:    id,
		DogID:     params.DogID,
		CheckInAt: now,
		Status:    status,
		Notes:     params.Notes,
	}, nil
}

func (r *SQLiteRepository) CheckOut(ctx context.Context, stayID string) (*Stay, error) {
	now := time.Now()
	status := "CHECKED_OUT"

	// Verify stay exists and is open
	// For simplicity, just update and check rows affected or fetch after
	query := `
		UPDATE stays SET check_out_at = ?, status = ?
		WHERE stay_id = ? AND status = 'CHECKED_IN'
	`
	res, err := r.db.ExecContext(ctx, query, now, status, stayID)
	if err != nil {
		return nil, fmt.Errorf("failed to check out: %w", err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, fmt.Errorf("stay not found or already checked out")
	}

	// Fetch updated
	var s Stay
	var checkOutAt sql.NullTime
	fetchQuery := `SELECT stay_id, dog_id, check_in_at, check_out_at, status, notes FROM stays WHERE stay_id = ?`
	if err := r.db.QueryRowContext(ctx, fetchQuery, stayID).Scan(&s.StayID, &s.DogID, &s.CheckInAt, &checkOutAt, &s.Status, &s.Notes); err != nil {
		return nil, err
	}
	if checkOutAt.Valid {
		s.CheckOutAt = &checkOutAt.Time
	}
	return &s, nil
}

func (r *SQLiteRepository) ListDogStays(ctx context.Context, dogID string) ([]*Stay, error) {
	query := `SELECT stay_id, dog_id, check_in_at, check_out_at, status, notes FROM stays WHERE dog_id = ? ORDER BY check_in_at DESC`
	rows, err := r.db.QueryContext(ctx, query, dogID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stays []*Stay
	for rows.Next() {
		var s Stay
		var checkOutAt sql.NullTime
		if err := rows.Scan(&s.StayID, &s.DogID, &s.CheckInAt, &checkOutAt, &s.Status, &s.Notes); err != nil {
			return nil, err
		}
		if checkOutAt.Valid {
			s.CheckOutAt = &checkOutAt.Time
		}
		stays = append(stays, &s)
	}
	return stays, nil
}

func (r *SQLiteRepository) ListCurrentStays(ctx context.Context) ([]*Stay, error) {
	query := `SELECT stay_id, dog_id, check_in_at, check_out_at, status, notes FROM stays WHERE status = 'CHECKED_IN' ORDER BY check_in_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stays []*Stay
	for rows.Next() {
		var s Stay
		var checkOutAt sql.NullTime
		if err := rows.Scan(&s.StayID, &s.DogID, &s.CheckInAt, &checkOutAt, &s.Status, &s.Notes); err != nil {
			return nil, err
		}
		if checkOutAt.Valid {
			s.CheckOutAt = &checkOutAt.Time
		}
		stays = append(stays, &s)
	}
	return stays, nil
}
