package event

import (
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type EventController struct {
}

func NewEventController() *EventController {
	return &EventController{}
}

func (event_ctrl *EventController) HandleEvent(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		// No token -> 401
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":       "unauthorized",
			"description": "Authorization header missing",
		})
		return
	}

	eventID := c.Query("eventid")
	if eventID == "" {
		// optional: wenn eventid Pflicht sein soll -> Fehler zurückgeben
		c.JSON(http.StatusBadRequest, gin.H{
			"error":       "missing_eventid",
			"description": "Query parameter 'eventid' is required",
		})
		return
	}

	// read raw body (no schema enforced here)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	// print to stdout (cmd)
	log.Printf("[EVENT '%s' RECEIVED]\nAuthorization: %s\nBody: %s\n", eventID, auth, string(body))

	// Respond 202 Accepted
	c.JSON(http.StatusAccepted, gin.H{
		"status":     "accepted",
		"receivedAt": time.Now().UTC().Format(time.RFC3339),
		"bytes":      len(body), // simple meta
	})
}
