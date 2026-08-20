package http

import (
	"net/http"

	"Post/internal/errs"
)

// @Summary Мой профиль
// @Description Возвращает логин текущего пользователя и все его статьи
// @Tags User
// @Produce json
// @Security LoginAuth
// @Success 200 {object} dto.MeResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /api/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	articles, err := h.articleService.GetArticlesByAuthor(r.Context(), userLogin)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"login":    userLogin,
		"articles": articles,
	})
}
