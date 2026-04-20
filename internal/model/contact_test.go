package model

import (
	"encoding/json"
	"testing"
)

func TestContactRequestJSON(t *testing.T) {
	input := `{"name":"Wafley","email":"wafley@example.com","message":"Hello"}`
	var req ContactRequest

	err := json.Unmarshal([]byte(input), &req)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if req.Name != "Wafley" {
		t.Errorf("Name 'Wafley' Expectations, can %s", req.Name)
	}
}