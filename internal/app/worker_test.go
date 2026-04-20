package app

import (
	"testing"
	"time"

	"github.com/wafley/client-ping/internal/model"
	"github.com/wafley/client-ping/internal/service"
)

type MockNotionSvc struct{}
func (m *MockNotionSvc) SendToNotion(e model.ContactEntry) error { return nil }

func TestDispatcher(t *testing.T) {
	mockSvc := &service.NotionService{
        Token:      "dummy",
        DatabaseID: "dummy",
        BaseURL:    "http://localhost", // Safe URL for testing
    }
    
    d := NewDispatcher(mockSvc)
    
    d.Run()

	// Send data to queue
	job := model.ContactEntry{
		Name:  "Test Worker",
		Email: "worker@test.com",
	}

	// Use select so that the test does not hang (deadlock) if the channel is full.
	select {
	case d.JobQueue <- job:
		// Successfully entered the queue
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Failed to send job to queue within 100ms")
	}

	// Give the worker a moment to process it.
	time.Sleep(50 * time.Millisecond)
}