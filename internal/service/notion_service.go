package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/wafley/client-ping/internal/model"
)

type NotionService struct {
	Token      string
	DatabaseID string
	BaseURL    string
}

func NewNotionService(token, dbID string) *NotionService {
	return &NotionService{
		Token:      token,
		DatabaseID: dbID,
		BaseURL:    "https://api.notion.com/v1/pages", // Default URL
	}
}

func (s *NotionService) SendToNotion(entry model.ContactEntry) error {
	url := s.BaseURL

	// This payload structure is customized according to the properties in your Notion database.
	payload := map[string]interface{}{
		"parent": map[string]string{"database_id": s.DatabaseID},
		"properties": map[string]interface{}{
			"Name": map[string]interface{}{
				"title": []map[string]interface{}{
					{
						"text": map[string]string{"content": entry.Name},
					},
				},
			},
			"Email": map[string]interface{}{
				"email": entry.Email,
			},
			"Message": map[string]interface{}{
				"rich_text": []map[string]interface{}{
					{
						"text": map[string]string{"content": entry.Message},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	// Required headers for Notion authentication
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Notion-Version", "2022-06-28")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("notion api error, status: %d", resp.StatusCode)
	}

	return nil
}