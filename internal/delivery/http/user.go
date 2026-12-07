package http

import (
	"fmt"
	"net/http"
	"strings"

	"Post/internal/delivery/dto"
	"Post/internal/domain"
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

// @Summary Обновить свою статью (из профиля)
// @Description Обновляет статью пользователя через form-data. Передавайте только те поля, которые хотите изменить. Доступно только автору статьи.
// @Tags User
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID статьи"
// @Param title formData string false "Заголовок (не менять — не передавать)"
// @Param description formData string false "Описание (не менять — не передавать)"
// @Param text formData string false "Текст статьи (не менять — не передавать)"
// @Param cover formData file false "Новая обложка (картинка)"
// @Param video formData file false "Новое видео"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/me/articles/{id} [put]
func (h *Handler) UpdateMyArticle(w http.ResponseWriter, r *http.Request) {
	author, ok := currentAuthor(r.Context())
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

	article, err := h.articleService.UpdateArticle(r.Context(), author, id, title, description, coverURL, text, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}

// @Summary Удалить свою статью (из профиля)
// @Description Удаляет статью. Доступно только автору статьи.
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
	author, ok := currentAuthor(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}
	id, err := parseID(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if err := h.articleService.DeleteArticle(r.Context(), author, id); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "статья удалена"})
}

// @Summary Обновить файлы своей статьи 
// @Description Позволяет заменить обложку и/или видео своей статьи.
// @Tags User
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID статьи"
// @Param cover formData file false "Новая обложка (картинка)"
// @Param video formData file false "Новое видео"
// @Success 200 {object} domain.Article
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Router /api/me/articles/{id}/files [put]
func (h *Handler) UpdateMyArticleFiles(w http.ResponseWriter, r *http.Request) {
	author, ok := currentAuthor(r.Context())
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

	article, err := h.articleService.UpdateArticleFiles(r.Context(), author, id, coverURL, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}
