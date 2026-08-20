package http

import (
	"context"
	"net/http"
	"strings"

	"Post/internal/domain"
	"Post/internal/errs"
)

type contextKey string

const (
	userLoginKey contextKey = "user_login"
)

// checkUserAuthentication — проверяет наличие непустого логина в хедере Login
func (h *Handler) checkUserAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login := strings.TrimSpace(r.Header.Get("Login"))
		if login == "" {
			h.handleError(w, errs.ErrUserNotAuthenticated)
			return
		}
		ctx := context.WithValue(r.Context(), userLoginKey, login)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// checkAdminAccess — проверяет что логин из хедера Login существует в таблице users с role='admin'
func (h *Handler) checkAdminAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login := strings.TrimSpace(r.Header.Get("Login"))
		if login == "" {
			h.handleError(w, errs.ErrUserNotAuthenticated)
			return
		}

		user, err := h.userService.GetByLogin(r.Context(), login)
		if err != nil {
			h.handleError(w, errs.ErrUserNotAuthenticated)
			return
		}
		if user.Role != domain.UserRoleAdmin {
			h.handleError(w, errs.ErrAccessDenied)
			return
		}

		ctx := context.WithValue(r.Context(), userLoginKey, login)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUserLogin(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(userLoginKey).(string)
	return value, ok && value != ""
}
