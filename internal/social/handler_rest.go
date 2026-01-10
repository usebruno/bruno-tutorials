package social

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
	r.Post("/dogs/{id}/friends/{friendId}", h.AddFriend)
	r.Delete("/dogs/{id}/friends/{friendId}", h.RemoveFriend)
	r.Get("/dogs/{id}/friends", h.ListFriends)
	return r
}

func (h *Handler) AddFriend(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	friendID := chi.URLParam(r, "friendId")

	if err := h.repo.AddFriend(r.Context(), id, friendID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	// Return a stub friendship object or just success
	json.NewEncoder(w).Encode(map[string]string{"status": "friendship created"})
}

func (h *Handler) RemoveFriend(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	friendID := chi.URLParam(r, "friendId")

	if err := h.repo.RemoveFriend(r.Context(), id, friendID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListFriends(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	friends, err := h.repo.ListFriends(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(friends)
}
