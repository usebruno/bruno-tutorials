package dogs

import "time"

type Dog struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Breed     string    `json:"breed"`
	OwnerID   string    `json:"owner_id"`
	Birthdate string    `json:"birthdate"` // simplified as string for tutorial
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateDogParams struct {
	Name      string `json:"name"`
	Breed     string `json:"breed"`
	OwnerID   string `json:"owner_id"`
	Birthdate string `json:"birthdate"`
	Notes     string `json:"notes"`
}

type UpdateDogParams struct {
	Name      *string `json:"name"`
	Breed     *string `json:"breed"`
	OwnerID   *string `json:"owner_id"`
	Birthdate *string `json:"birthdate"`
	Notes     *string `json:"notes"`
}
