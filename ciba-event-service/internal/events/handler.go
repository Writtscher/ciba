package events

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ciba-event-service/internal/api"
)

const (
	defaultEventDays = 7
	maxEventDays     = 90
)

// userEventFinder is the part of EventService the handler needs.
type userEventFinder interface {
	FindUserEvents(ctx context.Context, realm string, days int) ([]UserEvent, error)
}

// Handler implements the operations of api/openapi.yaml on the user events.
type Handler struct {
	service userEventFinder
}

func NewHandler(service *EventService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListEvents(ctx context.Context, request api.ListEventsRequestObject) (api.ListEventsResponseObject, error) {
	params := request.Params
	if params.Realm == "" {
		return api.ListEvents400JSONResponse{Message: "realm is required"}, nil
	}
	days := defaultEventDays
	if params.Days != nil {
		days = *params.Days
	}
	if days < 1 || days > maxEventDays {
		return api.ListEvents400JSONResponse{Message: fmt.Sprintf("days must be between 1 and %d", maxEventDays)}, nil
	}

	found, err := h.service.FindUserEvents(ctx, params.Realm, days)
	if err != nil {
		slog.ErrorContext(ctx, "user events not read", "realm", params.Realm, "error", err)
		return api.ListEvents500JSONResponse{Message: "events could not be read"}, nil
	}

	response := make(api.ListEvents200JSONResponse, 0, len(found))
	for _, event := range found {
		response = append(response, toAPIEvent(event))
	}
	return response, nil
}

func toAPIEvent(event UserEvent) api.UserEvent {
	apiEvent := api.UserEvent{
		Id:        event.ID,
		Type:      event.Type,
		RealmId:   pointerOrNil(event.RealmID),
		RealmName: pointerOrNil(event.RealmName),
		ClientId:  pointerOrNil(event.ClientID),
		UserId:    pointerOrNil(event.UserID),
		SessionId: pointerOrNil(event.SessionID),
		IpAddress: pointerOrNil(event.IPAddress),
		Error:     pointerOrNil(event.Error),
	}
	if event.Time != 0 {
		eventTime := time.UnixMilli(event.Time).UTC()
		apiEvent.Time = &eventTime
	}
	if len(event.Details) > 0 {
		apiEvent.Details = &event.Details
	}
	return apiEvent
}

func pointerOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
