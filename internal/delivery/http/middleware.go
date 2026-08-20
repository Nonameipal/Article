package http

import (
	"context"
	"net/http"
	"strconv"

	"Post/internal/errs"
)

type contextKey string

const (
	userIDKey   contextKey = "user_id"
	userNameKey contextKey = "user_name"
)

func (h *Handler) checkUserAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.ParseInt(r.Header.Get("UserID"), 10, 64)
		if err != nil || userID <= 0 {
			h.handleError(w, errs.ErrUserNotAuthenticated)
			return
		}
		user, err := h.authService.CheckUser(r.Context(), userID)
		if err != nil {
			h.handleError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, user.ID)
		ctx = context.WithValue(ctx, userNameKey, user.Name)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUserID(ctx context.Context) (int64, bool) {
	value, ok := ctx.Value(userIDKey).(int64)
	return value, ok && value > 0
}

func currentUserName(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(userNameKey).(string)
	return value, ok && value != ""
}
