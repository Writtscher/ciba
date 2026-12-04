package events

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ciba-event-service/internal/web"
)

const (
	defaultEventDays = 7
	maxEventDays     = 90
)

// userEventFinder is the part of EventService the handler needs.
type userEventFinder interface {
	FindUserEvents(ctx context.Context, realm string, days int) ([]UserEvent, error)
}

// EventResponse is a user event in the HTTP API. Fields without a value are left out.
type EventResponse struct {
	ID        string            `json:"id" example:"059c1ed4-efe0-47d8-a829-32c1aca9454a"`
	Time      *time.Time        `json:"time,omitempty" format:"date-time" example:"2026-12-03T08:30:00Z"`
	Type      string            `json:"type" example:"LOGIN_ERROR"`
	RealmID   string            `json:"realmId,omitempty"`
	RealmName string            `json:"realmName,omitempty" example:"ciba"`
	ClientID  string            `json:"clientId,omitempty" example:"ciba-dashboard"`
	UserID    string            `json:"userId,omitempty"`
	SessionID string            `json:"sessionId,omitempty"`
	IPAddress string            `json:"ipAddress,omitempty"`
	Error     string            `json:"error,omitempty" example:"invalid_user_credentials"`
	Details   map[string]string `json:"details,omitempty"`
}

// EventsAPI is the HTTP API of the user events; the server routes to it.
type EventsAPI interface {
	ListEvents(w http.ResponseWriter, r *http.Request)
}

// Handler serves the user events over HTTP.
type Handler struct {
	service userEventFinder
}

func NewHandler(service *EventService) *Handler {
	return &Handler{service: service}
}

// ListEvents godoc
//
//	@Summary		User events of a realm from the last days
//	@Description	Newest first, at most 1000, filtered by event time.
//	@Tags			events
//	@Produce		json
//	@Param			realm	query		string	true	"Name of the realm"
//	@Param			days	query		int		false	"Number of days back from now"	minimum(1)	maximum(90)	default(7)
//	@Success		200		{array}		EventResponse
//	@Failure		400		{object}	web.Error	"realm is missing or days is out of range"
//	@Failure		500		{object}	web.Error	"the events could not be read"
//	@Router			/api/events [get]
func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	realm := query.Get("realm")
	if realm == "" {
		web.WriteError(w, r, http.StatusBadRequest, "realm is required")
		return
	}
	days := defaultEventDays
	if value := query.Get("days"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxEventDays {
			web.WriteError(w, r, http.StatusBadRequest, fmt.Sprintf("days must be a number between 1 and %d", maxEventDays))
			return
		}
		days = parsed
	}

	found, err := h.service.FindUserEvents(r.Context(), realm, days)
	if err != nil {
		slog.ErrorContext(r.Context(), "user events not read", "realm", realm, "error", err)
		web.WriteError(w, r, http.StatusInternalServerError, "events could not be read")
		return
	}

	response := make([]EventResponse, 0, len(found))
	for _, event := range found {
		response = append(response, toEventResponse(event))
	}
	web.WriteJSON(w, r, http.StatusOK, response)
}

func toEventResponse(event UserEvent) EventResponse {
	response := EventResponse{
		ID:        event.ID,
		Type:      event.Type,
		RealmID:   event.RealmID,
		RealmName: event.RealmName,
		ClientID:  event.ClientID,
		UserID:    event.UserID,
		SessionID: event.SessionID,
		IPAddress: event.IPAddress,
		Error:     event.Error,
		Details:   event.Details,
	}
	if event.Time != 0 {
		eventTime := time.UnixMilli(event.Time).UTC()
		response.Time = &eventTime
	}
	return response
}
