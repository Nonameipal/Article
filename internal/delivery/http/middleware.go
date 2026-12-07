package http

import (
	"context"
	"net/http"
	"strings"

	auth "github.com/Nonameipal/AO"

	"Post/internal/domain"
	"Post/internal/errs"
)

func (h *Handler) checkAdminAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.ClaimsFromContext(r.Context())
		if !ok {
			h.handleError(w, errs.ErrUserNotAuthenticated)
			return
		}
		if claims.HasRole(auth.RoleSuperAdmin) {
			next.ServeHTTP(w, r)
			return
		}
		isAdmin, err := h.userService.IsAdmin(r.Context(), claims.EmployeeID)
		if err != nil {
			h.handleError(w, err)
			return
		}
		if !isAdmin {
			h.handleError(w, errs.ErrAccessDenied)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func currentAuthor(ctx context.Context) (domain.Author, bool) {
	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims.EmployeeID <= 0 {
		return domain.Author{}, false
	}
	return domain.Author{
		EmployeeID: claims.EmployeeID,
		Login:      claims.Login,
		Name:       strings.TrimSpace(claims.FirstName + " " + claims.LastName),
	}, true
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
