package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"
	"github.com/gorilla/mux"
)

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	articleID, err := parseArticleID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	var request dto.CreateCommentRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}
	comment, err := h.commentService.CreateComment(r.Context(), userLogin, articleID, request.ParentID, request.Text)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}

func (h *Handler) GetArticleComments(w http.ResponseWriter, r *http.Request) {
	articleID, err := parseArticleID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	comments, err := h.commentService.GetArticleComments(r.Context(), articleID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comments)
}

func (h *Handler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	var request dto.UpdateCommentRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}
	comment, err := h.commentService.UpdateComment(r.Context(), userLogin, id, request.Text)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comment)
}

func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.commentService.DeleteComment(r.Context(), userLogin, id); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseArticleID(r *http.Request) (int64, error) {
	vars := mux.Vars(r)
	value := vars["article_id"]
	if value == "" {
		value = vars["id"]
	}
	id, err := parseIDFromValue(value)
	if err != nil {
		return 0, errs.ErrInvalidID
	}
	return id, nil
}
