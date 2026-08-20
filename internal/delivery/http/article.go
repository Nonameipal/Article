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

func (h *Handler) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	userLogin, ok := currentUserLogin(r.Context())
	if !ok {
		h.handleError(w, errs.ErrUserNotAuthenticated)
		return
	}

	var request dto.CreateArticleRequest
	if err := decodeJSON(r, &request); err != nil {
		h.handleError(w, err)
		return
	}

	media := toDomainMedia(request.Media)
	article, err := h.articleService.CreateArticle(r.Context(), userLogin, request.Title, request.Description, request.CoverURL, request.Text, media)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, article)
}

func (h *Handler) GetAllArticles(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		h.handleError(w, err)
		return
	}
	articles, err := h.articleService.GetAllArticles(r.Context(), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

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
	
	// Fetch comments and attach them to the article
	comments, err := h.commentService.GetArticleComments(r.Context(), id)
	if err == nil {
		article.Comments = comments
	}

	writeJSON(w, http.StatusOK, article)
}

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
