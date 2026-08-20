package dto

import "Post/internal/domain"

type ErrorResponse struct {
	Error string `json:"error"`
}

type MeResponse struct {
	Login    string                  `json:"login"`
	Articles []domain.ArticlePreview `json:"articles"`
}

type UploadResponse struct {
	Media []domain.Media `json:"media"`
}
