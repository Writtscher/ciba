package permissions

import (
	"context"
	"encoding/json"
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

// maxBodyBytes limits the body of a request that sets permissions.
const maxBodyBytes = 64 << 10

// SetRequest is the body of a request that sets the permissions of a user.
type SetRequest struct {
	Permissions []string `json:"permissions" example:"events:read,users:read"`
}

// permissionManager is the part of Service the handler needs.
type permissionManager interface {
	FindPermissions(ctx context.Context, userID string) ([]string, error)
	SetPermissions(ctx context.Context, userID string, permissions []string) ([]string, error)
}

// Handler serves the permissions of users over HTTP.
type Handler struct {
	service permissionManager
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

// SetPermissions godoc
//
//	@Summary		Set the permissions of a user
//	@Description	Replaces the permissions of the user; duplicates are removed, an empty list
//	@Description	removes all permissions. The cache is updated.
//	@Tags			permissions
//	@Accept			json
//	@Produce		json
//	@Param			userId	path		string		true	"ID of the user"
//	@Param			body	body		SetRequest	true	"the new permissions"
//	@Success		200		{object}	Response	"the stored permissions"
//	@Failure		400		{object}	web.Error	"userId is blank or the body is invalid"
//	@Failure		500		{object}	web.Error	"the permissions could not be set"
//	@Router			/api/users/{userId}/permissions [put]
func (h *Handler) SetPermissions(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("userId"))
	if userID == "" {
		web.WriteError(w, r, http.StatusBadRequest, "userId is required")
		return
	}
	var request SetRequest
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(&request); err != nil {
		web.WriteError(w, r, http.StatusBadRequest, `body must be {"permissions":[...]}`)
		return
	}
	if message := validate(request.Permissions); message != "" {
		web.WriteError(w, r, http.StatusBadRequest, message)
		return
	}

	permissions, err := h.service.SetPermissions(r.Context(), userID, request.Permissions)
	if err != nil {
		slog.ErrorContext(r.Context(), "permissions not set", "userId", userID, "error", err)
		web.WriteError(w, r, http.StatusInternalServerError, "permissions could not be set")
		return
	}
	if permissions == nil {
		permissions = []string{}
	}
	web.WriteJSON(w, r, http.StatusOK, Response{UserID: userID, Permissions: permissions})
}

// validate returns why permissions cannot be set, or "" if they can. A missing list and null
// both decode to nil; an empty list is allowed.
func validate(permissions []string) string {
	if permissions == nil {
		return "permissions is required"
	}
	for _, permission := range permissions {
		if strings.TrimSpace(permission) == "" {
			return "permissions must not be blank"
		}
	}
	return ""
}
