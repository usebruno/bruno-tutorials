package attendance

import (
	"encoding/json"
	"net/http"
	"time"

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

	// Public routes
	r.Get("/dogs/{id}/stays", h.ListDogStays)
	r.Get("/stays/current", h.ListCurrentStays)
	r.Get("/ws/attendance", h.hub.HandleWebSocket)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				token := r.Header.Get("Authorization")
				// Hard-coded token for tutorial purposes
				// never do this in production
				if token != "Bearer my-secret-token" {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		r.Post("/dogs/{id}/checkin", h.CheckIn)
		r.Post("/stays/{stayId}/checkout", h.CheckOut)
		r.Post("/dogs/{id}/checkout", h.CheckOutByDog)
	})

	return r
}

type WSEvent struct {
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

func (h *Handler) CheckIn(w http.ResponseWriter, r *http.Request) {
	dogID := chi.URLParam(r, "id")
	var params CheckInParams
	// allow empty body if just dogID is needed, but we check body for notes
	_ = json.NewDecoder(r.Body).Decode(&params)
	params.DogID = dogID

	stay, err := h.repo.CheckIn(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict) // Using Conflict for "already checked in" roughly
		return
	}

	// Notify
	event := WSEvent{
		Type:      "CHECK_IN",
		Timestamp: time.Now(),
		Payload:   stay,
	}
	bytes, _ := json.Marshal(event)
	h.hub.broadcast <- bytes

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(stay)
}

func (h *Handler) CheckOut(w http.ResponseWriter, r *http.Request) {
	stayID := chi.URLParam(r, "stayId")
	stay, err := h.repo.CheckOut(r.Context(), stayID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Notify
	event := WSEvent{
		Type:      "CHECK_OUT",
		Timestamp: time.Now(),
		Payload:   stay,
	}
	bytes, _ := json.Marshal(event)
	h.hub.broadcast <- bytes

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stay)
}

func (h *Handler) CheckOutByDog(w http.ResponseWriter, r *http.Request) {
	dogID := chi.URLParam(r, "id")
	// Find open stay
	stay, err := h.repo.GetOpenStay(r.Context(), dogID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if stay == nil {
		http.Error(w, "dog is not checked in", http.StatusBadRequest)
		return
	}

	// Proceed to check out
	stay, err = h.repo.CheckOut(r.Context(), stay.StayID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Notify
	event := WSEvent{
		Type:      "CHECK_OUT",
		Timestamp: time.Now(),
		Payload:   stay,
	}
	bytes, _ := json.Marshal(event)
	h.hub.broadcast <- bytes

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stay)
}

func (h *Handler) ListDogStays(w http.ResponseWriter, r *http.Request) {
	dogID := chi.URLParam(r, "id")
	stays, err := h.repo.ListDogStays(r.Context(), dogID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stays)
}

func (h *Handler) ListCurrentStays(w http.ResponseWriter, r *http.Request) {
	stays, err := h.repo.ListCurrentStays(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stays)
}
