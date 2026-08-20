package http

import (
	"net/http"

	"Post/internal/domain"
	"Post/internal/errs"
)

// @Summary Загрузить файлы
// @Description Загружает файлы и возвращает массив ссылок
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Security LoginAuth
// @Param files formData file true "Файлы для загрузки"
// @Success 200 {object} dto.UploadResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /api/upload [post]
func (h *Handler) UploadFiles(w http.ResponseWriter, r *http.Request) {
	_, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}

	if err := r.ParseMultipartForm(1 << 30); err != nil {
		h.handleError(w, errs.ErrInvalidRequestBody)
		return
	}

	var files []domain.UploadFile
	fileHeaders := r.MultipartForm.File["files"]

	for _, fh := range fileHeaders {
		f, err := fh.Open()
		if err != nil {
			h.handleError(w, errs.ErrInvalidRequestBody)
			return
		}
		defer f.Close()

		files = append(files, domain.UploadFile{
			Reader:      f,
			Filename:    fh.Filename,
			Size:        fh.Size,
			ContentType: fh.Header.Get("Content-Type"),
		})
	}

	media, err := h.uploadService.UploadFiles(r.Context(), files)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"media": media,
	})
}
