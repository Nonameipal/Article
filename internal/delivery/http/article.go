package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Post/internal/delivery/dto"
	"Post/internal/domain"
	"Post/internal/errs"
	"github.com/gorilla/mux"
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
// @Description Создаёт новую статью от лица пользователя вместе с файлами
// @Tags Articles
// @Accept multipart/form-data
// @Produce json
// @Security LoginAuth
// @Param title formData string true "Заголовок"
// @Param description formData string true "Описание"
// @Param text formData string true "Текст статьи"
// @Param cover formData file false "Обложка (картинка, макс 1)"
// @Param video formData file false "Видео (макс 1)"
// @Success 201 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /api/articles [post]
func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}

	if err := r.ParseMultipartForm(1 << 30); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}
	defer r.MultipartForm.RemoveAll()

	title := r.FormValue("title")
	description := r.FormValue("description")
	text := r.FormValue("text")

	coverHeaders := r.MultipartForm.File["cover"]
	videoHeaders := r.MultipartForm.File["video"]

	if len(coverHeaders) > 1 {
		h.handleError(w, fmt.Errorf("%w: не больше 1 обложки", errs.ErrInvalidFieldValue))
		return
	}
	if len(videoHeaders) > 1 {
		h.handleError(w, fmt.Errorf("%w: не больше 1 видео", errs.ErrInvalidFieldValue))
		return
	}

	var uploadFiles []domain.UploadFile
	var toClose []func() error

	defer func() {
		for _, closeFunc := range toClose {
			_ = closeFunc()
		}
	}()

	if len(coverHeaders) == 1 {
		contentType := coverHeaders[0].Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "image/") {
			h.handleError(w, fmt.Errorf("%w: файл обложки должен быть картинкой", errs.ErrInvalidFieldValue))
			return
		}
		f, err := coverHeaders[0].Open()
		if err != nil {
			h.handleError(w, errs.ErrInvalidRequestBody)
			return
		}
		toClose = append(toClose, f.Close)
		uploadFiles = append(uploadFiles, domain.UploadFile{
			Reader:      f,
			Filename:    coverHeaders[0].Filename,
			Size:        coverHeaders[0].Size,
			ContentType: contentType,
		})
	}

	if len(videoHeaders) == 1 {
		contentType := videoHeaders[0].Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "video/") {
			h.handleError(w, fmt.Errorf("%w: файл видео должен быть видео-формата", errs.ErrInvalidFieldValue))
			return
		}
		f, err := videoHeaders[0].Open()
		if err != nil {
			h.handleError(w, errs.ErrInvalidRequestBody)
			return
		}
		toClose = append(toClose, f.Close)
		uploadFiles = append(uploadFiles, domain.UploadFile{
			Reader:      f,
			Filename:    videoHeaders[0].Filename,
			Size:        videoHeaders[0].Size,
			ContentType: contentType,
		})
	}

	var coverURL string
	var media []domain.Media

	if len(uploadFiles) > 0 {
		uploaded, err := h.uploadService.UploadFiles(r.Context(), uploadFiles)
		if err != nil {
			h.handleError(w, err)
			return
		}

		if len(coverHeaders) == 1 {
			coverURL = uploaded[0].URL
			media = append(media, uploaded...)
		} else {
			media = append(media, uploaded...)
		}
	}

	article, err := h.articleService.CreateArticle(r.Context(), userLogin, title, description, coverURL, text, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, article)
}

// @Summary Получить все статьи, или поиск по названию
// @Description Возвращает список всех опубликованных статей. Если передан параметр query ищет по заголовку.
// @Tags Articles
// @Produce json
// @Param query query string false "Поисковый запрос (если не передан возвращаются все статьи)"
// @Param limit query int false "Лимит (по умолчанию 20)"
// @Param offset query int false "Смещение (по умолчанию 0)"
// @Success 200 {array} domain.ArticlePreview
// @Failure 400 {object} dto.ErrorResponse
// @Router /api/articles [get]
func (h *Handler) GetAllArticles(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		h.handleError(w, err)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("query"))

	var articles []domain.ArticlePreview
	if query != "" {
		articles, err = h.articleService.SearchArticles(r.Context(), query, limit, offset)
	} else {
		articles, err = h.articleService.GetAllArticles(r.Context(), limit, offset)
	}
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

// @Summary Получить статью по ID
// @Description Возвращает полную статью со всеми медиа и деревом комментариев
// @Tags Articles
// @Produce json
// @Param id path int true "ID статьи"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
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
	comments, err := h.commentService.GetArticleComments(r.Context(), id)
	if err == nil {
		article.Comments = comments
	}

	writeJSON(w, http.StatusOK, article)
}

// @Summary Поиск статей
// @Description Ищет статьи по заголовку и описанию
// @Tags Articles
// @Produce json
// @Param query query string true "Поисковый запрос"
// @Param limit query int false "Лимит (по умолчанию 20)"
// @Param offset query int false "Смещение (по умолчанию 0)"
// @Success 200 {array} domain.ArticlePreview
// @Failure 400 {object} dto.ErrorResponse
// @Router /api/articles/search [get]
func (h *Handler) SearchArticles(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	limit, offset, err := parsePagination(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	articles, err := h.articleService.SearchArticles(r.Context(), query, limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

// @Summary Обновить свою статью
// @Description Обновляет статью (только если вы автор)
// @Tags Articles
// @Accept json
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Param input body dto.UpdateArticleRequest true "Новые данные статьи"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/articles/{id} [put]
func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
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
	var request dto.UpdateArticleRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, err)
		return
	}

	media := toDomainMedia(request.Media)
	article, err := h.articleService.UpdateArticle(r.Context(), userLogin, id, request.Title, request.Description, request.CoverURL, request.Text, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}

// @Summary Обновить файлы статьи
// @Description Позволяет заменить картинку (обложку) и/или видео статьи
// @Tags Articles
// @Accept multipart/form-data
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Param cover formData file false "Новая обложка (картинка)"
// @Param video formData file false "Новое видео"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/articles/{id}/files [put]
func (h *Handler) UpdateFiles(w http.ResponseWriter, r *http.Request) {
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

	if err := r.ParseMultipartForm(1 << 30); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}
	defer r.MultipartForm.RemoveAll()

	coverHeaders := r.MultipartForm.File["cover"]
	videoHeaders := r.MultipartForm.File["video"]

	if len(coverHeaders) == 0 && len(videoHeaders) == 0 {
		h.handleError(w, fmt.Errorf("%w: нет файлов для обновления", errs.ErrInvalidFieldValue))
		return
	}
	if len(coverHeaders) > 1 {
		h.handleError(w, fmt.Errorf("%w: не больше 1 обложки", errs.ErrInvalidFieldValue))
		return
	}
	if len(videoHeaders) > 1 {
		h.handleError(w, fmt.Errorf("%w: не больше 1 видео", errs.ErrInvalidFieldValue))
		return
	}

	var uploadFiles []domain.UploadFile
	var toClose []func() error

	defer func() {
		for _, closeFunc := range toClose {
			_ = closeFunc()
		}
	}()

	if len(coverHeaders) == 1 {
		contentType := coverHeaders[0].Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "image/") {
			h.handleError(w, fmt.Errorf("%w: файл обложки должен быть картинкой", errs.ErrInvalidFieldValue))
			return
		}
		f, err := coverHeaders[0].Open()
		if err != nil {
			h.handleError(w, errs.ErrInvalidRequestBody)
			return
		}
		toClose = append(toClose, f.Close)
		uploadFiles = append(uploadFiles, domain.UploadFile{
			Reader:      f,
			Filename:    coverHeaders[0].Filename,
			Size:        coverHeaders[0].Size,
			ContentType: contentType,
		})
	}

	if len(videoHeaders) == 1 {
		contentType := videoHeaders[0].Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "video/") {
			h.handleError(w, fmt.Errorf("%w: файл видео должен быть видео-формата", errs.ErrInvalidFieldValue))
			return
		}
		f, err := videoHeaders[0].Open()
		if err != nil {
			h.handleError(w, errs.ErrInvalidRequestBody)
			return
		}
		toClose = append(toClose, f.Close)
		uploadFiles = append(uploadFiles, domain.UploadFile{
			Reader:      f,
			Filename:    videoHeaders[0].Filename,
			Size:        videoHeaders[0].Size,
			ContentType: contentType,
		})
	}

	var coverURL string
	var media []domain.Media

	if len(uploadFiles) > 0 {
		uploaded, err := h.uploadService.UploadFiles(r.Context(), uploadFiles)
		if err != nil {
			h.handleError(w, err)
			return
		}

		if len(coverHeaders) == 1 {
			coverURL = uploaded[0].URL
		}
		media = append(media, uploaded...)
	}

	article, err := h.articleService.UpdateArticleFiles(r.Context(), userLogin, id, coverURL, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}

// @Summary Удалить свою статью
// @Description Удаляет статью (только если вы автор). Возвращает сообщение.
// @Tags Articles
// @Produce json
// @Security LoginAuth
// @Param id path int true "ID статьи"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/articles/{id} [delete]
func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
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
	if err := h.articleService.DeleteArticle(r.Context(), userLogin, id); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "статья удалена"})
}

func toDomainMedia(items []dto.MediaRequest) []domain.Media {
	result := make([]domain.Media, len(items))
	for i, item := range items {
		result[i] = domain.Media{Type: item.Type, URL: item.URL, SortOrder: i + 1}
	}
	return result
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		return 0, errs.ErrInvalidID
	}
	return id, nil
}

func parsePagination(r *http.Request) (int, int, error) {
	limit := 20
	offset := 0
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed <= 0 || parsed > 100 {
			return 0, 0, errs.ErrInvalidFieldValue
		}
		limit = parsed
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return 0, 0, errs.ErrInvalidFieldValue
		}
		offset = parsed
	}
	return limit, offset, nil
}
