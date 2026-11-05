package http

import (
	"net/http"

	"Post/internal/delivery/dto"
	"Post/internal/errs"

	"github.com/gorilla/mux"
)

// @Summary Создать комментарий
// @Description Создаёт корневой комментарий к статье или ответ на другой комментарий (если передан parent_id)
// @Tags Comments
// @Accept json
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Param input body dto.CreateCommentRequest true "Данные комментария"
// @Success 201 {object} domain.Comment
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /api/articles/{id}/comments [post]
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

// @Summary Получить комментарии статьи
// @Description Возвращает дерево комментариев для указанной статьи
// @Tags Comments
// @Produce json
// @Param id path int true "ID статьи"
// @Success 200 {array} domain.Comment
// @Failure 400 {object} dto.ErrorResponse
// @Router /api/articles/{id}/comments [get]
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

// @Summary Обновить комментарий
// @Description Изменяет текст комментария (только для автора)
// @Tags Comments
// @Accept json
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID комментария"
// @Param input body dto.UpdateCommentRequest true "Новый текст"
// @Success 200 {object} domain.Comment
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/comments/{id} [put]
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

// @Summary Удалить комментарий
// @Description Удаляет комментарий (только для автора)
// @Tags Comments
// @Security LoginAuth
// @Param id path int true "ID комментария"
// @Success 204
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/comments/{id} [delete]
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

// @Summary Поставить/убрать лайк на комментарий
// @Description Если лайка нет — ставит, если уже есть — убирает (тоггл)
// @Tags Comments
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID комментария"
// @Success 200 {object} map[string]bool "liked: true/false"
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /api/comments/{id}/like [post]
func (h *Handler) TurnCommentLike(w http.ResponseWriter, r *http.Request) {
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
	liked, err := h.commentService.TurnCommentLike(r.Context(), userLogin, id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"liked": liked})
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
