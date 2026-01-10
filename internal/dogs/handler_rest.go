package dogs

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.CreateDog)
	r.Get("/{id}", h.GetDog)
	r.Patch("/{id}", h.UpdateDog)
	r.Delete("/{id}", h.DeleteDog)
	r.Get("/", h.ListDogs)
	return r
}

func (h *Handler) CreateDog(w http.ResponseWriter, r *http.Request) {
	var params CreateDogParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dog, err := h.repo.Create(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dog)
}

func (h *Handler) GetDog(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dog, err := h.repo.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dog)
}

func (h *Handler) UpdateDog(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var params UpdateDogParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dog, err := h.repo.Update(r.Context(), id, params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dog)
}

func (h *Handler) DeleteDog(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListDogs(w http.ResponseWriter, r *http.Request) {
	ownerID := r.URL.Query().Get("ownerId")
	nameFilter := r.URL.Query().Get("name")

	dogs, err := h.repo.List(r.Context(), ownerID, nameFilter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dogs)
}
