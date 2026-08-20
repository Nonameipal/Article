package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"
)

// @Summary Админ: обновить любую статью
// @Description Позволяет администратору обновить статью, игнорируя проверку владельца
// @Tags Admin
// @Accept json
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Param input body dto.UpdateArticleRequest true "Данные статьи"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/admin/articles/{id} [put]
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

// @Summary Админ: удалить любую статью
// @Description Позволяет администратору удалить любую статью
// @Tags Admin
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/admin/articles/{id} [delete]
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

// @Summary Админ: удалить любой комментарий
// @Description Позволяет администратору удалить любой комментарий
// @Tags Admin
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID комментария"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/admin/comments/{id} [delete]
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
