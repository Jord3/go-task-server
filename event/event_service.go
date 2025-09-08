package event

import (
	"bytes"
	"encoding/json"
	"example/task-server/auth"
	"fmt"
	"log"
	"net/http"
	"time"
)

type EventCaller interface {
	CallEvent(id string, payload map[string]interface{}) (string, error)
}

type EventService struct {
	BaseURL       string
	Client        *http.Client
	TokenProvider auth.TokenProvider
}

type CallRequest struct {
	ID      string         `json:"id"`
	Payload map[string]any `json:"payload"`
}

func NewEventService(baseURL string) *EventService {
	return &EventService{
		BaseURL:       "http://localhost:8080",
		Client:        &http.Client{Timeout: 5 * time.Second},
		TokenProvider: auth.TokenProviderFunc(func() (string, error) { return "Dummy", nil }),
	}
}

func (s *EventService) CallEvent(eventId string, payload map[string]interface{}) (string, error) {
	// Ziel-URL zusammensetzen, z.B. /api/v1/events
	url := fmt.Sprintf("%s/api/v1/events?eventid=%s", s.BaseURL, eventId)

	// Payload als JSON
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	// Request erstellen
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	bearerToken, err := s.TokenProvider.BearerToken()
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", bearerToken)

	// Request senden
	log.Printf("[SendEvent]\nClient is %+v", s.Client)
	resp, err := s.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Antwort auslesen
	var buf bytes.Buffer
	_, err = buf.ReadFrom(resp.Body)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
