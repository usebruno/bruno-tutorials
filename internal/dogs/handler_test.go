package dogs

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// MockRepository implements Repository for testing
type MockRepository struct {
	CreateFunc func(ctx context.Context, params CreateDogParams) (*Dog, error)
	GetFunc    func(ctx context.Context, id string) (*Dog, error)
	UpdateFunc func(ctx context.Context, id string, params UpdateDogParams) (*Dog, error)
	DeleteFunc func(ctx context.Context, id string) error
	ListFunc   func(ctx context.Context, ownerID string, nameFilter string) ([]*Dog, error)
}

func (m *MockRepository) Create(ctx context.Context, params CreateDogParams) (*Dog, error) {
	return m.CreateFunc(ctx, params)
}

func (m *MockRepository) Get(ctx context.Context, id string) (*Dog, error) {
	return m.GetFunc(ctx, id)
}

func (m *MockRepository) Update(ctx context.Context, id string, params UpdateDogParams) (*Dog, error) {
	return m.UpdateFunc(ctx, id, params)
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	return m.DeleteFunc(ctx, id)
}

func (m *MockRepository) List(ctx context.Context, ownerID string, nameFilter string) ([]*Dog, error) {
	return m.ListFunc(ctx, ownerID, nameFilter)
}

func TestHandler_CreateDog(t *testing.T) {
	mockRepo := &MockRepository{
		CreateFunc: func(ctx context.Context, params CreateDogParams) (*Dog, error) {
			return &Dog{
				ID:        "123",
				Name:      params.Name,
				Breed:     params.Breed,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}

	h := NewHandler(mockRepo)

	payload := map[string]string{
		"name":  "Buddy",
		"breed": "Golden Retriever",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/dogs", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(h.CreateDog)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var dog Dog
	json.NewDecoder(rr.Body).Decode(&dog)
	if dog.Name != "Buddy" {
		t.Errorf("handler returned unexpected body: got %v want %v", dog.Name, "Buddy")
	}
}

func TestHandler_ListDogs(t *testing.T) {
	mockRepo := &MockRepository{
		ListFunc: func(ctx context.Context, ownerID string, nameFilter string) ([]*Dog, error) {
			return []*Dog{
				{ID: "1", Name: "Rex"},
				{ID: "2", Name: "Spot"},
			}, nil
		},
	}

	h := NewHandler(mockRepo)

	req, _ := http.NewRequest("GET", "/dogs", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(h.ListDogs)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var dogs []*Dog
	json.NewDecoder(rr.Body).Decode(&dogs)
	if len(dogs) != 2 {
		t.Errorf("handler returned unexpected number of dogs: got %v want 2", len(dogs))
	}
}
