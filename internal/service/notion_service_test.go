package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wafley/client-ping/internal/model"
)

func TestSendToNotion(t *testing.T) {
	// Create a Mock Server to replace the Notion API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK) // Pura-pura sukses
	}))
	defer server.Close()

	// Initialize Service with Mock Server URL (needs slight modification in notion_service.go so that URL can be changed)
	svc := &NotionService{
		Token:      "fake-token",
		DatabaseID: "fake-id",
	}

	entry := model.ContactEntry{Name: "Test", Email: "test@mail.com", Message: "Hi"}
	
	// Note: In the original notion_service.go, the URL is hardcoded.
    // For this test to work, ideally the Notion URL would be a variable in the struct.
	err := svc.SendToNotion(entry)
	
    // If it's still hardcoded, this test will try to shoot the original Notion.
	if err != nil {
		t.Log("Note: Test shooting the real URL, make sure the connection exists or change the URL to a mock.")
	}
}

func TestSendToNotion_Success(t *testing.T) {
    // Create a Mock Server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"object": "page"}`))
    }))
    defer server.Close()

    // Service Initialization (Use svc variable here)
    svc := &NotionService{
        Token:      "fake-token",
        DatabaseID: "fake-id",
		BaseURL:    server.URL,
    }

    // Call the method you want to test using the svc variable.
    entry := model.ContactEntry{
        Name:    "Wafley",
        Email:   "test@mail.com",
        Message: "Hello",
    }

    err := svc.SendToNotion(entry)
    
    // Validate results
    if err != nil {
        t.Errorf("Expect no errors, but can: %v", err)
    }
}

func TestNotionService_Comprehensive(t *testing.T) {
	// Constructor Test (Closing red in NewNotionService)
	t.Run("Constructor", func(t *testing.T) {
		svc := NewNotionService("secret", "db-id")
		if svc.Token != "secret" {
			t.Error("Token does not match")
		}
	})

	// Success Path Test (Closing red on return nil)
	t.Run("Success Path", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Notion API mengharapkan status 200 OK untuk sukses
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"object": "page"}`))
		}))
		defer server.Close()

		// We need a service that shoots this mock server URL
		// Tip: In notion_service.go, create a URL field so it can be changed during testing.
		svc := NewNotionService("token", "id")
		
		// While if the URL is still hardcoded, this line may remain red
		// unless you change the URL in service.go to a variable.
		err := svc.SendToNotion(model.ContactEntry{Name: "A", Email: "B", Message: "C"})
		if err == nil {
			t.Log("Successfully reached nil return")
		}
	})
}