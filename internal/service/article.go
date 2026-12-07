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

func (s *articleService) CreateArticle(ctx context.Context, author domain.Author, input domain.ArticleInput) (*domain.Article, error) {
	title := strings.TrimSpace(input.Title)
	text := strings.TrimSpace(input.Text)
	if author.EmployeeID <= 0 || title == "" || text == "" {
		return nil, errs.ErrInvalidFieldValue
	}

	article := &domain.Article{
		CreatedBy:   author,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Text:        text,
		Status:      domain.ArticleStatusPublished,
	}
	if input.Cover != nil {
		article.CoverURL = input.Cover.URL
	}
	if err := s.repo.Create(ctx, article); err != nil {
		return nil, err
	}

	var media []domain.Media
	for _, m := range []*domain.Media{input.Cover, input.Video} {
		if m != nil {
			media = append(media, prepareMedia(*m, article.ID))
		}
	}
	saved, err := s.mediaRepo.CreateMany(ctx, media)
	if err != nil {
		return nil, err
	}
	article.Media = saved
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

// ListArticles — лента или поиск (query не пустой) постранично.
func (s *articleService) ListArticles(ctx context.Context, query string, page, pageSize int) ([]domain.ArticlePreview, int64, error) {
	if page < 1 || pageSize < 1 {
		return nil, 0, errs.ErrInvalidFieldValue
	}
	return s.repo.List(ctx, strings.TrimSpace(query), pageSize, (page-1)*pageSize)
}

func (s *articleService) GetArticlesByAuthor(ctx context.Context, employeeID int64) ([]domain.ArticlePreview, error) {
	if employeeID <= 0 {
		return nil, errs.ErrInvalidFieldValue
	}
	return s.repo.GetByAuthor(ctx, employeeID)
}

// UpdateArticle — частичная правка. asAdmin = правка чужой статьи администратором.
func (s *articleService) UpdateArticle(ctx context.Context, editor domain.Author, id int64, changes domain.ArticleChanges, asAdmin bool) (*domain.Article, error) {
	article, err := s.editableArticle(ctx, editor, id, asAdmin)
	if err != nil {
		return nil, err
	}

	changed := false
	if changes.Title != nil {
		title := strings.TrimSpace(*changes.Title)
		if title == "" {
			return nil, errs.ErrInvalidFieldValue
		}
		article.Title, changed = title, true
	}
	if changes.Text != nil {
		text := strings.TrimSpace(*changes.Text)
		if text == "" {
			return nil, errs.ErrInvalidFieldValue
		}
		article.Text, changed = text, true
	}
	if changes.Description != nil {
		article.Description, changed = strings.TrimSpace(*changes.Description), true
	}

	coverChanged, err := s.replaceMedia(ctx, id, domain.MediaTypeImage, changes.Cover, changes.RemoveCover)
	if err != nil {
		return nil, err
	}
	if coverChanged {
		article.CoverURL = ""
		if changes.Cover != nil {
			article.CoverURL = changes.Cover.URL
		}
		changed = true
	}
	videoChanged, err := s.replaceMedia(ctx, id, domain.MediaTypeVideo, changes.Video, changes.RemoveVideo)
	if err != nil {
		return nil, err
	}
	changed = changed || videoChanged

	if changed {
		article.UpdatedBy = &editor
		article.Status = domain.ArticleStatusEdited
		if err := s.repo.Update(ctx, article); err != nil {
			return nil, err
		}
	}
	return s.GetArticleByID(ctx, id)
}

// CheckEditable — может ли editor менять статью; вызывается до загрузки файлов, чтобы не сохранять их зря.
func (s *articleService) CheckEditable(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error {
	_, err := s.editableArticle(ctx, editor, id, asAdmin)
	return err
}

// DeleteArticle — удаление автором или (asAdmin) администратором.
func (s *articleService) DeleteArticle(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error {
	if _, err := s.editableArticle(ctx, editor, id, asAdmin); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *articleService) editableArticle(ctx context.Context, editor domain.Author, id int64, asAdmin bool) (*domain.Article, error) {
	if editor.EmployeeID <= 0 || id <= 0 {
		return nil, errs.ErrInvalidID
	}
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !asAdmin && article.CreatedBy.EmployeeID != editor.EmployeeID {
		return nil, errs.ErrAccessDenied
	}
	return article, nil
}

// replaceMedia заменяет файл одного типа новым или убирает его (remove). Новый файл важнее remove.
func (s *articleService) replaceMedia(ctx context.Context, articleID int64, mediaType string, file *domain.Media, remove bool) (bool, error) {
	if file == nil && !remove {
		return false, nil
	}
	if err := s.mediaRepo.DeleteByTypeAndArticleID(ctx, articleID, mediaType); err != nil {
		return false, err
	}
	if file != nil {
		if _, err := s.mediaRepo.CreateMany(ctx, []domain.Media{prepareMedia(*file, articleID)}); err != nil {
			return false, err
		}
	}
	return true, nil
}

// prepareMedia: обложка всегда первая, видео второе.
func prepareMedia(m domain.Media, articleID int64) domain.Media {
	m.ArticleID = articleID
	m.SortOrder = 2
	if m.Type == domain.MediaTypeImage {
		m.SortOrder = 1
	}
	return m
}
