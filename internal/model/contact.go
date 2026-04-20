package model

import "time"

// ContactRequest adalah struktur data yang dikirim dari Frontend
type ContactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// ContactEntry adalah struktur data yang akan kita simpan/kirim ke Notion
type ContactEntry struct {
	ID        string    `json:"id,omitempty"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}