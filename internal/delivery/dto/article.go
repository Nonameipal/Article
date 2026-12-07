package dto

import "Post/internal/domain"

// ArticleListResponse — страница ленты или поиска.
type ArticleListResponse struct {
	Items      []domain.ArticlePreview `json:"items"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
}
