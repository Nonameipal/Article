package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"
)

func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	var request dto.SignInRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}
	user, err := h.authService.SignIn(r.Context(), request.Login, request.Password)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": dto.SignInResponse{
			UserID: user.ID,
			Role:   user.Role,
		},
	})
}
