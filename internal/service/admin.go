package service

import (
	"context"
	"strings"

	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"
)

type adminService struct {
	articleRepo ports.ArticleRepository
	commentRepo ports.CommentRepository
	mediaRepo   ports.MediaRepository
}

func NewAdminService(
	articleRepo ports.ArticleRepository,
	commentRepo ports.CommentRepository,
	mediaRepo ports.MediaRepository,
) ports.AdminService {
	return &adminService{
		articleRepo: articleRepo,
		commentRepo: commentRepo,
		mediaRepo:   mediaRepo,
	}
}

// AdminUpdateArticle — редактирует любую статью без проверки владельца
func (s *adminService) AdminUpdateArticle(ctx context.Context, adminLogin string, id int64, title, description, text string, media []domain.Media) (*domain.Article, error) {
	if strings.TrimSpace(adminLogin) == "" || id <= 0 {
		return nil, errs.ErrInvalidID
	}
	article, err := s.articleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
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
	article.UpdatedBy = &adminLogin // фиксируем логин админа

	if err := s.articleRepo.Update(ctx, article); err != nil {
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

// AdminDeleteArticle — удаляет любую статью без проверки владельца (soft delete)
func (s *adminService) AdminDeleteArticle(ctx context.Context, adminLogin string, id int64) error {
	if strings.TrimSpace(adminLogin) == "" || id <= 0 {
		return errs.ErrInvalidID
	}
	if _, err := s.articleRepo.GetByID(ctx, id); err != nil {
		return err
	}
	return s.articleRepo.Delete(ctx, id)
}

// AdminDeleteComment — удаляет любой комментарий без проверки владельца (soft delete)
func (s *adminService) AdminDeleteComment(ctx context.Context, adminLogin string, id int64) error {
	if strings.TrimSpace(adminLogin) == "" || id <= 0 {
		return errs.ErrInvalidID
	}
	if _, err := s.commentRepo.GetByID(ctx, id); err != nil {
		return err
	}
	return s.commentRepo.Delete(ctx, id)
}
