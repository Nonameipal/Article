package service

import (
	"context"
	"strings"

	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"
)

type articleService struct {
	repo      ports.ArticleRepository
	mediaRepo ports.MediaRepository
}

func NewArticleService(repo ports.ArticleRepository, mediaRepo ports.MediaRepository) ports.ArticleService {
	return &articleService{repo: repo, mediaRepo: mediaRepo}
}

func (s *articleService) CreateArticle(ctx context.Context, login, title, description, text string, media []domain.Media) (*domain.Article, error) {
	if strings.TrimSpace(login) == "" {
		return nil, errs.ErrAccessDenied
	}
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	text = strings.TrimSpace(text)
	if title == "" || description == "" || text == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	if err := validateMedia(media); err != nil {
		return nil, err
	}

	article := &domain.Article{
		CreatedBy:   login,
		Title:       title,
		Description: description,
		Text:        text,
		Status:      domain.ArticleStatusPublished,
	}

	if err := s.repo.Create(ctx, article); err != nil {
		return nil, err
	}

	if len(media) > 0 {
		for i := range media {
			media[i].ArticleID = article.ID
			media[i].SortOrder = i + 1
		}
		if err := s.mediaRepo.CreateMany(ctx, media); err != nil {
			_ = s.repo.Delete(ctx, article.ID)
			return nil, err
		}
		article.Media = media
	}

	return article, nil
}

func (s *articleService) GetArticleByID(ctx context.Context, id int64) (*domain.Article, error) {
	if id <= 0 {
		return nil, errs.ErrInvalidID
	}
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	media, err := s.mediaRepo.GetByArticleID(ctx, id)
	if err != nil {
		return nil, err
	}
	article.Media = media
	return article, nil
}

func (s *articleService) GetAllArticles(ctx context.Context, limit, offset int) ([]domain.Article, error) {
	limit, offset = normalizePagination(limit, offset)
	articles, err := s.repo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	for i := range articles {
		media, err := s.mediaRepo.GetByArticleID(ctx, articles[i].ID)
		if err != nil {
			return nil, err
		}
		articles[i].Media = media
	}
	return articles, nil
}

func (s *articleService) SearchArticles(ctx context.Context, query string, limit, offset int) ([]domain.Article, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	limit, offset = normalizePagination(limit, offset)
	return s.repo.Search(ctx, query, limit, offset)
}

func (s *articleService) UpdateArticle(ctx context.Context, login string, id int64, title, description, text string, media []domain.Media) (*domain.Article, error) {
	if strings.TrimSpace(login) == "" || id <= 0 {
		return nil, errs.ErrInvalidID
	}
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if article.CreatedBy != login {
		return nil, errs.ErrAccessDenied
	}

	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	text = strings.TrimSpace(text)
	if title == "" || description == "" || text == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	if err := validateMedia(media); err != nil {
		return nil, err
	}

	article.Title = title
	article.Description = description
	article.Text = text
	article.Status = domain.ArticleStatusEdited
	article.UpdatedBy = &login

	if err := s.repo.Update(ctx, article); err != nil {
		return nil, err
	}
	if err := s.mediaRepo.DeleteByArticleID(ctx, id); err != nil {
		return nil, err
	}
	for i := range media {
		media[i].ArticleID = id
		media[i].SortOrder = i + 1
	}
	if err := s.mediaRepo.CreateMany(ctx, media); err != nil {
		return nil, err
	}
	article.Media = media
	return article, nil
}

func (s *articleService) DeleteArticle(ctx context.Context, login string, id int64) error {
	if strings.TrimSpace(login) == "" || id <= 0 {
		return errs.ErrInvalidID
	}
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if article.CreatedBy != login {
		return errs.ErrAccessDenied
	}
	return s.repo.Delete(ctx, id)
}

func validateMedia(media []domain.Media) error {
	for _, item := range media {
		if item.Type != "image" && item.Type != "video" {
			return errs.ErrInvalidFieldValue
		}
		if strings.TrimSpace(item.URL) == "" {
			return errs.ErrInvalidFieldValue
		}
	}
	return nil
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
