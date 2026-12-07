package http

import (
	"errors"
	"net/http"

	"Post/internal/errs"
	"Post/internal/logger"
	"Post/internal/service/ports"
	auth "github.com/Nonameipal/AO"
	"github.com/gorilla/mux"
)

type Handler struct {
	router         *mux.Router
	authMiddleware *auth.Middleware
	articleService ports.ArticleService
	commentService ports.CommentService
	adminService   ports.AdminService
	userService    ports.UserService
	uploadService  ports.UploadService
}

func NewHandler(
	authMiddleware *auth.Middleware,
	articleService ports.ArticleService,
	commentService ports.CommentService,
	adminService ports.AdminService,
	userService ports.UserService,
	uploadService ports.UploadService,
) *Handler {
	return &Handler{
		authMiddleware: authMiddleware,
		articleService: articleService,
		commentService: commentService,
		adminService:   adminService,
		userService:    userService,
		uploadService:  uploadService,
	}
}

func (h *Handler) GetRouter() *mux.Router {
	return h.router
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, errs.ErrInvalidRequestBody), errors.Is(err, errs.ErrInvalidFieldValue), errors.Is(err, errs.ErrInvalidID), errors.Is(err, errs.ErrParentArticleMismatch):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, errs.ErrUserNotAuthenticated):
		status = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, errs.ErrAccessDenied):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, errs.ErrUserNotFound), errors.Is(err, errs.ErrArticleNotFound), errors.Is(err, errs.ErrCommentNotFound), errors.Is(err, errs.ErrParentCommentNotFound):
		status = http.StatusNotFound
		message = err.Error()
	default:
		logger.GetLogger().Error().Err(err).Msg("request failed")
	}

	writeJSON(w, status, map[string]string{"error": message})
}
