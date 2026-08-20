package http

import (
	"context"
	"net/http"
	"strings"

	"Post/internal/errs"
)

type contextKey string

const (
	userIDKey contextKey = "user_id"
	roleKey   contextKey = "role"
)

func (h *Handler) checkUserAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login := strings.TrimSpace(r.Header.Get("X-Login"))
		password := r.Header.Get("X-Password")
		user, err := h.authService.SignIn(r.Context(), login, password)
		if err != nil {
			h.handleError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, user.ID)
		ctx = context.WithValue(ctx, roleKey, user.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUserID(ctx context.Context) (int64, bool) {
	value, ok := ctx.Value(userIDKey).(int64)
	return value, ok && value > 0
}

func currentUserRole(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(roleKey).(string)
	return value, ok && value != ""
}

func (h *Handler) checkIsAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := currentUserRole(r.Context())
		if !ok || role != "ADMIN" {
			h.handleError(w, errs.ErrAccessDenied)
			return
		}
		next.ServeHTTP(w, r)
	})
}
