package http

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Post/internal/configs"
	"Post/internal/domain"
	"Post/internal/errs"
)

// formMemory — сколько формы держать в памяти; остальное multipart пишет во временные файлы.
const formMemory = 32 << 20

// articleForm — поля формы статьи. nil = поле не передано.
type articleForm struct {
	title       *string
	description *string
	text        *string
	cover       *multipart.FileHeader
	video       *multipart.FileHeader
	removeCover bool
	removeVideo bool
}

// parseArticleForm читает multipart-форму статьи. Весь запрос ограничен суммой лимитов файлов,
// поэтому слишком большой файл отклоняется, не дожидаясь конца загрузки.
func parseArticleForm(w http.ResponseWriter, r *http.Request) (*articleForm, func(), error) {
	params := configs.AppSettings.UploadParams
	maxBody := (params.MaxImageSizeMB + params.MaxVideoSizeMB + 1) << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)

	if err := r.ParseMultipartForm(formMemory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, func() {}, fmt.Errorf("%w: обложка до %d МБ, видео до %d МБ", errs.ErrFileTooLarge, params.MaxImageSizeMB, params.MaxVideoSizeMB)
		}
		return nil, func() {}, errs.ErrInvalidRequestBody
	}
	cleanup := func() { _ = r.MultipartForm.RemoveAll() }

	form := &articleForm{
		title:       formField(r, "title"),
		description: formField(r, "description"),
		text:        formField(r, "text"),
	}
	var err error
	if form.removeCover, err = formBool(r, "remove_cover"); err != nil {
		return nil, cleanup, err
	}
	if form.removeVideo, err = formBool(r, "remove_video"); err != nil {
		return nil, cleanup, err
	}
	if form.cover, err = formFile(r, "cover", "image/", "обложки", "картинкой"); err != nil {
		return nil, cleanup, err
	}
	if form.video, err = formFile(r, "video", "video/", "видео", "видео-формата"); err != nil {
		return nil, cleanup, err
	}
	return form, cleanup, nil
}

// upload сохраняет файлы формы и возвращает их как медиа статьи (nil — файла нет).
func (h *Handler) upload(ctx context.Context, form *articleForm) (cover, video *domain.Media, err error) {
	headers := make([]*multipart.FileHeader, 0, 2)
	for _, fh := range []*multipart.FileHeader{form.cover, form.video} {
		if fh != nil {
			headers = append(headers, fh)
		}
	}
	if len(headers) == 0 {
		return nil, nil, nil
	}

	files := make([]domain.UploadFile, 0, len(headers))
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			return nil, nil, errs.ErrInvalidRequestBody
		}
		defer f.Close()
		files = append(files, domain.UploadFile{
			Reader:      f,
			Filename:    fh.Filename,
			Size:        fh.Size,
			ContentType: fh.Header.Get("Content-Type"),
		})
	}

	uploaded, err := h.uploadService.UploadFiles(ctx, files)
	if err != nil {
		return nil, nil, err
	}
	for i := range uploaded {
		switch uploaded[i].Type {
		case domain.MediaTypeImage:
			cover = &uploaded[i]
		case domain.MediaTypeVideo:
			video = &uploaded[i]
		}
	}
	return cover, video, nil
}

// withUploadDeadline даёт роутам с файлами UPLOAD_TIMEOUT_SECONDS вместо общих 15 секунд сервера.
func withUploadDeadline(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline := time.Now().Add(time.Duration(configs.AppSettings.UploadParams.UploadTimeout) * time.Second)
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(deadline)
		_ = rc.SetWriteDeadline(deadline)
		next(w, r)
	})
}

func formField(r *http.Request, key string) *string {
	values, ok := r.MultipartForm.Value[key]
	if !ok || len(values) == 0 {
		return nil
	}
	value := values[0]
	return &value
}

func formBool(r *http.Request, key string) (bool, error) {
	value := formField(r, key)
	if value == nil || strings.TrimSpace(*value) == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(strings.TrimSpace(*value))
	if err != nil {
		return false, fmt.Errorf("%w: %s должно быть true или false", errs.ErrInvalidFieldValue, key)
	}
	return b, nil
}

func formFile(r *http.Request, key, typePrefix, what, kind string) (*multipart.FileHeader, error) {
	headers := r.MultipartForm.File[key]
	switch {
	case len(headers) == 0:
		return nil, nil
	case len(headers) > 1:
		return nil, fmt.Errorf("%w: не больше 1 %s", errs.ErrInvalidFieldValue, what)
	case !strings.HasPrefix(headers[0].Header.Get("Content-Type"), typePrefix):
		return nil, fmt.Errorf("%w: файл %s должен быть %s", errs.ErrInvalidFieldValue, what, kind)
	}
	return headers[0], nil
}
