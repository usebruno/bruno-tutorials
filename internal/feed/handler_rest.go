package feed

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo Repository
	hub  *Hub
}

func NewHandler(repo Repository, hub *Hub) *Handler {
	return &Handler{repo: repo, hub: hub}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/dogs/{id}/posts", h.CreatePost)
	r.Get("/dogs/{id}/feed", h.GetFeed)
	r.Get("/ws/feed", h.hub.HandleWebSocket)
	return r
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	dogID := chi.URLParam(r, "id")
	var params CreatePostParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	params.DogID = dogID

	post, err := h.repo.Create(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Notify
	h.hub.broadcast <- post

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func (h *Handler) GetFeed(w http.ResponseWriter, r *http.Request) {
	dogID := chi.URLParam(r, "id")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	offset := 0
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}

	posts, err := h.repo.List(r.Context(), dogID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
