package dto

import "Post/internal/domain"

type ErrorResponse struct {
	Error string `json:"error"`
}

type MeResponse struct {
	Employee domain.Author           `json:"employee"`
	Articles []domain.ArticlePreview `json:"articles"`
	IsAdmin  bool                    `json:"is_admin"`
}
