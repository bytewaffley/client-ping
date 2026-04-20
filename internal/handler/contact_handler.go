package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/wafley/client-ping/internal/app"
	"github.com/wafley/client-ping/internal/model"
)

type ContactHandler struct {
	dispatcher *app.Dispatcher
}

func NewContactHandler(d *app.Dispatcher) *ContactHandler {
	return &ContactHandler{dispatcher: d}
}

func (h *ContactHandler) SubmitContact(w http.ResponseWriter, r *http.Request) {
	// Protection: Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.ContactRequest

	// Decode JSON sent by Frontend
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Simple Validation
	if req.Name == "" || req.Email == "" || req.Message == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"error": "All fields must be filled in"})
		return
	}

	// Transformasi ke model internal
	entry := model.ContactEntry{
		Name:      req.Name,
		Email:     req.Email,
		Message:   req.Message,
		CreatedAt: time.Now(),
	}

	// Insert to Channel (Asynchronous)
	// Don't wait for Notion to finish, immediately respond to the user.
	h.dispatcher.JobQueue <- entry

	// Give a success response to the frontend
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted) // 202 Accepted
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Your message has been received and is being processed!",
	})
}