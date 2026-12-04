package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"ciba-event-service/internal/api"
	"ciba-event-service/internal/events"
)

const (
	defaultEventDays = 7
	maxEventDays     = 90
)

// EventFinder finds the stored user events of a realm.
type EventFinder interface {
	FindSince(ctx context.Context, realm string, since time.Time) ([]events.UserEvent, error)
}

// eventsHandler implements the operations of api/openapi.yaml on the user events.
type eventsHandler struct {
	finder EventFinder
	now    func() time.Time
}

// newEventsRoutes registers the generated routes of api/openapi.yaml on mux. Invalid parameters
// are answered with 400 and an api.Error, like the handler's own checks.
func newEventsRoutes(mux *http.ServeMux, handler *eventsHandler) {
	strict := api.NewStrictHandlerWithOptions(handler, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeError(http.StatusBadRequest),
		ResponseErrorHandlerFunc: writeError(http.StatusInternalServerError),
	})
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       mux,
		ErrorHandlerFunc: writeError(http.StatusBadRequest),
	})
}

func (h *eventsHandler) ListEvents(ctx context.Context, request api.ListEventsRequestObject) (api.ListEventsResponseObject, error) {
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

	since := h.now().AddDate(0, 0, -days)
	found, err := h.finder.FindSince(ctx, params.Realm, since)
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

func toAPIEvent(event events.UserEvent) api.UserEvent {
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

func writeError(code int) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(api.Error{Message: err.Error()}); err != nil {
			slog.WarnContext(r.Context(), "error response not written", "error", err)
		}
	}
}
