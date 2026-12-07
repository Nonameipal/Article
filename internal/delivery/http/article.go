package http

import (
	"net/http"
	"strconv"
	"strings"

	"Post/internal/delivery/dto"
	"Post/internal/domain"
	"Post/internal/errs"
	"github.com/gorilla/mux"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// @Summary Проверка доступности сервера
// @Description Возвращает статус 200 если сервер работает
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func (h *Handler) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// @Summary Создать статью
// @Description Создаёт статью от лица пользователя вместе с файлами. Обложка до MAX_IMAGE_SIZE_MB (30 МБ), видео до MAX_VIDEO_SIZE_MB (250 МБ).
// @Tags Articles
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param title formData string true "Заголовок"
// @Param description formData string false "Описание"
// @Param text formData string true "Текст статьи"
// @Param cover formData file false "Обложка (картинка, макс 1)"
// @Param video formData file false "Видео (макс 1)"
// @Success 201 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 413 {object} dto.ErrorResponse "Файл больше лимита"
// @Router /api/articles [post]
func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	author, ok := currentAuthor(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	form, cleanup, err := parseArticleForm(w, r)
	defer cleanup()
	if err != nil {
		h.handleError(w, err)
		return
	}
	cover, video, err := h.upload(r.Context(), form)
	if err != nil {
		h.handleError(w, err)
		return
	}

	article, err := h.articleService.CreateArticle(r.Context(), author, domain.ArticleInput{
		Title:       valueOf(form.title),
		Description: valueOf(form.description),
		Text:        valueOf(form.text),
		Cover:       cover,
		Video:       video,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, article)
}

// @Summary Лента статей
// @Description Опубликованные статьи, новые сверху, постранично. Поиск — GET /api/articles/search.
// @Tags Articles
// @Produce json
// @Param page query int false "Номер страницы, с 1 (по умолчанию 1)"
// @Param page_size query int false "Статей на странице, 1–100 (по умолчанию 20)"
// @Success 200 {object} dto.ArticleListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/articles [get]
func (h *Handler) GetAllArticles(w http.ResponseWriter, r *http.Request) {
	h.writeArticleList(w, r, "")
}

// @Summary Поиск статей
// @Description Ищет по заголовку и описанию, постранично.
// @Tags Articles
// @Produce json
// @Param query query string true "Поисковый запрос"
// @Param page query int false "Номер страницы, с 1 (по умолчанию 1)"
// @Param page_size query int false "Статей на странице, 1–100 (по умолчанию 20)"
// @Success 200 {object} dto.ArticleListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/articles/search [get]
func (h *Handler) SearchArticles(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		h.handleError(w, errs.ErrInvalidFieldValue)
		return
	}
	h.writeArticleList(w, r, query)
}

func (h *Handler) writeArticleList(w http.ResponseWriter, r *http.Request, query string) {
	page, pageSize, err := parsePage(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	articles, total, err := h.articleService.ListArticles(r.Context(), query, page, pageSize)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.ArticleListResponse{
		Items:      articles,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
	})
}

// @Summary Получить статью по ID
// @Description Возвращает полную статью со всеми медиа и деревом комментариев
// @Tags Articles
// @Produce json
// @Param id path int true "ID статьи"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/articles/{id} [get]
func (h *Handler) GetArticleByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	article, err := h.articleService.GetArticleByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	article.Comments = []domain.Comment{}
	comments, err := h.commentService.GetArticleComments(r.Context(), id)
	if err == nil {
		article.Comments = comments
	}

	writeJSON(w, http.StatusOK, article)
}

// updateArticle — общая частичная правка для автора (PUT /api/me/articles/{id}) и админа (PUT /api/admin/articles/{id}).
func (h *Handler) updateArticle(w http.ResponseWriter, r *http.Request, asAdmin bool) {
	editor, ok := currentAuthor(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.articleService.CheckEditable(r.Context(), editor, id, asAdmin); err != nil {
		h.handleError(w, err)
		return
	}
	form, cleanup, err := parseArticleForm(w, r)
	defer cleanup()
	if err != nil {
		h.handleError(w, err)
		return
	}
	cover, video, err := h.upload(r.Context(), form)
	if err != nil {
		h.handleError(w, err)
		return
	}

	article, err := h.articleService.UpdateArticle(r.Context(), editor, id, domain.ArticleChanges{
		Title:       form.title,
		Description: form.description,
		Text:        form.text,
		Cover:       cover,
		Video:       video,
		RemoveCover: form.removeCover,
		RemoveVideo: form.removeVideo,
	}, asAdmin)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}

// deleteArticle — общее удаление для автора и админа.
func (h *Handler) deleteArticle(w http.ResponseWriter, r *http.Request, asAdmin bool) {
	editor, ok := currentAuthor(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.articleService.DeleteArticle(r.Context(), editor, id, asAdmin); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "статья удалена"})
}

func valueOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		return 0, errs.ErrInvalidID
	}
	return id, nil
}

func parsePage(r *http.Request) (int, int, error) {
	page, pageSize := 1, defaultPageSize
	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return 0, 0, errs.ErrInvalidFieldValue
		}
		page = parsed
	}
	if value := r.URL.Query().Get("page_size"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxPageSize {
			return 0, 0, errs.ErrInvalidFieldValue
		}
		pageSize = parsed
	}
	return page, pageSize, nil
}
