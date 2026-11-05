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

func (s *articleService) CreateArticle(ctx context.Context, login, title, description, coverURL, text string, media []domain.Media) (*domain.Article, error) {
	login = strings.TrimSpace(login)
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	coverURL = strings.TrimSpace(coverURL)
	text = strings.TrimSpace(text)

	if login == "" || title == "" || text == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	if err := validateMedia(media); err != nil {
		return nil, err
	}

	article := &domain.Article{
		CreatedBy:   login,
		Title:       title,
		Description: description,
		CoverURL:    coverURL,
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
		savedMedia, err := s.mediaRepo.CreateMany(ctx, media)
		if err != nil {
			return nil, err
		}
		article.Media = savedMedia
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

func (s *articleService) GetAllArticles(ctx context.Context, limit, offset int) ([]domain.ArticlePreview, error) {
	limit, offset = normalizePagination(limit, offset)
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *articleService) GetArticlesByAuthor(ctx context.Context, login string) ([]domain.ArticlePreview, error) {
	if strings.TrimSpace(login) == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	return s.repo.GetByAuthor(ctx, login)
}

func (s *articleService) SearchArticles(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	limit, offset = normalizePagination(limit, offset)
	return s.repo.Search(ctx, query, limit, offset)
}

func (s *articleService) UpdateArticle(ctx context.Context, login string, id int64, title, description, coverURL, text string, media []domain.Media) (*domain.Article, error) {
	login = strings.TrimSpace(login)
	if login == "" || id <= 0 {
		return nil, errs.ErrInvalidID
	}

	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if article.CreatedBy != login {
		return nil, errs.ErrAccessDenied
	}

	changed := false
	if v := strings.TrimSpace(title); v != "" {
		article.Title = v
		changed = true
	}
	if v := strings.TrimSpace(description); v != "" {
		article.Description = v
		changed = true
	}
	if v := strings.TrimSpace(coverURL); v != "" {
		article.CoverURL = v
		changed = true
	}
	if v := strings.TrimSpace(text); v != "" {
		article.Text = v
		changed = true
	}

	if len(media) > 0 {
		if err := validateMedia(media); err != nil {
			return nil, err
		}
		if err := s.mediaRepo.DeleteByArticleID(ctx, id); err != nil {
			return nil, err
		}
		for i := range media {
			media[i].ArticleID = id
			media[i].SortOrder = i + 1
		}
		savedMedia, err := s.mediaRepo.CreateMany(ctx, media)
		if err != nil {
			return nil, err
		}
		article.Media = savedMedia
		changed = true
	} else {
		existing, err := s.mediaRepo.GetByArticleID(ctx, id)
		if err == nil {
			article.Media = existing
		}
	}

	if changed {
		article.UpdatedBy = &login
		article.Status = domain.ArticleStatusEdited
		if err := s.repo.Update(ctx, article); err != nil {
			return nil, err
		}
	}

	return article, nil
}

func (s *articleService) UpdateArticleFiles(ctx context.Context, login string, id int64, coverURL string, media []domain.Media) (*domain.Article, error) {
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if article.CreatedBy != login {
		return nil, errs.ErrAccessDenied
	}

	for i := range media {
		if err := s.mediaRepo.DeleteByTypeAndArticleID(ctx, id, media[i].Type); err != nil {
			return nil, err
		}

		media[i].ArticleID = id
		if media[i].Type == "image" {
			media[i].SortOrder = 1
		} else {
			media[i].SortOrder = 2
		}
	}

	if len(media) > 0 {
		if _, err := s.mediaRepo.CreateMany(ctx, media); err != nil {
			return nil, err
		}
	}

	if coverURL != "" {
		article.CoverURL = coverURL
		article.UpdatedBy = &login
		if err := s.repo.Update(ctx, article); err != nil {
			return nil, err
		}
	}

	return s.GetArticleByID(ctx, id)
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
	for _, m := range media {
		if m.URL == "" {
			return errs.ErrInvalidFieldValue
		}
	}
	return nil
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func (s *articleService) ArticleLike(ctx context.Context, articleID int64, login string) error {
	if articleID <= 0 {
		return errs.ErrInvalidID
	}
	if _, err := s.repo.GetByID(ctx, articleID); err != nil {
		return errs.ErrArticleNotFound
	}

	return s.repo.LikeArticle(ctx, articleID, login)
}
