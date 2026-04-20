package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wafley/client-ping/internal/app"
)

func TestSubmitContactHandler_Errors(t *testing.T) {
	// Dispatcher Setup (Without original service to avoid shooting Notion during testing)
	dispatcher := app.NewDispatcher(nil)
	h := NewContactHandler(dispatcher)

	t.Run("Invalid Method - GET", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/contact", nil)
		rec := httptest.NewRecorder()

		h.SubmitContact(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expectation 405, can %d", rec.Code)
		}
	})

	t.Run("Malformed JSON", func(t *testing.T) {
		// Sending corrupted JSON (missing quotes or brackets)
		body := `{"name": "Wafley", "email": "test@mail.com", "message": ` 
		req := httptest.NewRequest("POST", "/api/contact", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.SubmitContact(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("Expectation 400, can %d", rec.Code)
		}
	})
}

func TestSubmitContactHandler_Success(t *testing.T) {
	// Setup: We need a dispatcher so that the channel is not nil
	dispatcher := app.NewDispatcher(nil)
	h := NewContactHandler(dispatcher)

	t.Run("Full Success Path", func(t *testing.T) {
		// Complete data according to struct model.ContactRequest
		body := `{"name": "Wafley", "email": "admin@wafley.com", "message": "Halo Mentor!"}`
		req := httptest.NewRequest("POST", "/api/contact", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.SubmitContact(rec, req)

		// Check if the status is 202 Accepted
		if rec.Code != http.StatusAccepted {
			t.Errorf("Expectation 202, can %d", rec.Code)
		}
	})

	t.Run("Validation Error - Empty Field", func(t *testing.T) {
		// Incomplete data to trigger if req.Name == ""
		body := `{"name": "", "email": "test@mail.com", "message": ""}`
		req := httptest.NewRequest("POST", "/api/contact", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.SubmitContact(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("Expectation 422, can %d", rec.Code)
		}
	})
}