package http

import (
	"net/http"
)

// @Summary Админ: изменить любую статью
// @Description Частичная правка, как PUT /api/me/articles/{id}, но без проверки автора: передавайте только то, что меняете. Пустой description очищает его. remove_cover / remove_video убирают файл.
// @Tags Admin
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
// @Router /api/admin/articles/{id} [put]
func (h *Handler) AdminUpdateArticle(w http.ResponseWriter, r *http.Request) {
	h.updateArticle(w, r, true)
}

// @Summary Админ: удалить любую статью
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID статьи"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/admin/articles/{id} [delete]
func (h *Handler) AdminDeleteArticle(w http.ResponseWriter, r *http.Request) {
	h.deleteArticle(w, r, true)
}

// @Summary Админ: удалить любой комментарий
// @Description Комментарий получает статус deleted. Если на него есть ответы, в дереве остаётся заглушка с пустым текстом.
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID комментария"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/admin/comments/{id} [delete]
func (h *Handler) AdminDeleteComment(w http.ResponseWriter, r *http.Request) {
	h.deleteComment(w, r, true)
}
