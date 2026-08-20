package http

import (
	"net/http"

	"Post/internal/errs"
)

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	userName, ok := currentUserName(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":   userID,
		"name": userName,
	})
}
