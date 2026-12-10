package permissions

import (
	"log/slog"
	"net/http"
	"strings"

	"ciba-user-permission-service/internal/web"
)

// Response is the permissions of a user in the HTTP API.
type Response struct {
	UserID      string   `json:"userId" example:"059c1ed4-efe0-47d8-a829-32c1aca9454a"`
	Permissions []string `json:"permissions" example:"events:read,users:read"`
}

// Handler serves the permissions of users over HTTP.
type Handler struct {
	service permissionFinder
}

// NewHandler returns a Handler that finds the permissions through service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetPermissions godoc
//
//	@Summary		Permissions of a user
//	@Description	For now every user gets the same static list.
//	@Tags			permissions
//	@Produce		json
//	@Param			userId	path		string	true	"ID of the user"
//	@Success		200		{object}	Response
//	@Failure		400		{object}	web.Error	"userId is required"
//	@Failure		500		{object}	web.Error	"the permissions could not be read"
//	@Router			/api/users/{userId}/permissions [get]
func (h *Handler) GetPermissions(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("userId"))
	if userID == "" {
		web.WriteError(w, r, http.StatusBadRequest, "userId is required")
		return
	}
	permissions, err := h.service.FindPermissions(r.Context(), userID)
	if err != nil {
		slog.ErrorContext(r.Context(), "permissions not read", "userId", userID, "error", err)
		web.WriteError(w, r, http.StatusInternalServerError, "permissions could not be read")
		return
	}
	if permissions == nil {
		permissions = []string{}
	}
	web.WriteJSON(w, r, http.StatusOK, Response{UserID: userID, Permissions: permissions})
}
