package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"
)

func (h *Handler) AdminUpdateArticle(w http.ResponseWriter, r *http.Request) {
	adminLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	var request dto.UpdateArticleRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, err)
		return
	}

	media := toDomainMedia(request.Media)
	article, err := h.adminService.AdminUpdateArticle(r.Context(), adminLogin, id, request.Title, request.Description, request.CoverURL, request.Text, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}


func (h *Handler) AdminDeleteArticle(w http.ResponseWriter, r *http.Request) {
	adminLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.adminService.AdminDeleteArticle(r.Context(), adminLogin, id); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "статья удалена"})
}

func (h *Handler) AdminDeleteComment(w http.ResponseWriter, r *http.Request) {
	adminLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.adminService.AdminDeleteComment(r.Context(), adminLogin, id); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "комментарий удалён"})
}


