package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"
	auth "github.com/Nonameipal/AO"
)

// @Summary Мой профиль
// @Description Возвращает текущего сотрудника (из токена), все его статьи и is_admin (super_admin или роль post: admin)
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.MeResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /api/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	author, ok := currentAuthor(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	articles, err := h.articleService.GetArticlesByAuthor(r.Context(), author.EmployeeID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	claims, _ := auth.ClaimsFromContext(r.Context())
	writeJSON(w, http.StatusOK, dto.MeResponse{Employee: author, Articles: articles, IsAdmin: isAdmin(claims)})
}

// @Summary Изменить свою статью
// @Description Частичная правка: передавайте только то, что меняете. Пустой description очищает его, пустые title и text — ошибка. Новые cover/video заменяют старые, remove_cover / remove_video убирают файл. Доступно только автору.
// @Tags User
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID статьи"
// @Param title formData string false "Заголовок (не менять — не передавать)"
// @Param description formData string false "Описание (не менять — не передавать, пустое — очистить)"
// @Param text formData string false "Текст (не менять — не передавать)"
// @Param cover formData file false "Новая обложка"
// @Param video formData file false "Новое видео"
// @Param remove_cover formData bool false "Убрать обложку"
// @Param remove_video formData bool false "Убрать видео"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 413 {object} dto.ErrorResponse "Файл больше лимита"
// @Router /api/me/articles/{id} [put]
func (h *Handler) UpdateMyArticle(w http.ResponseWriter, r *http.Request) {
	h.updateArticle(w, r, false)
}

// @Summary Удалить свою статью
// @Description Доступно только автору статьи.
// @Tags User
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID статьи"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/me/articles/{id} [delete]
func (h *Handler) DeleteMyArticle(w http.ResponseWriter, r *http.Request) {
	h.deleteArticle(w, r, false)
}
