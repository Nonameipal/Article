package service

import (
	"context"
	"strings"

	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"
)

type commentService struct {
	repo        ports.CommentRepository
	articleRepo ports.ArticleRepository
	likeRepo    ports.LikeRepository
}

func NewCommentService(repo ports.CommentRepository, articleRepo ports.ArticleRepository, likeRepo ports.LikeRepository) ports.CommentService {
	return &commentService{repo: repo, articleRepo: articleRepo, likeRepo: likeRepo}
}

func (s *commentService) CreateComment(ctx context.Context, login string, articleID int64, parentID *int64, text string) (*domain.Comment, error) {
	if strings.TrimSpace(login) == "" || articleID <= 0 {
		return nil, errs.ErrInvalidID
	}
	if strings.TrimSpace(text) == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	if _, err := s.articleRepo.GetByID(ctx, articleID); err != nil {
		return nil, err
	}
	if parentID != nil {
		parent, err := s.repo.GetByID(ctx, *parentID)
		if err != nil {
			return nil, errs.ErrParentCommentNotFound
		}
		if parent.ArticleID != articleID {
			return nil, errs.ErrParentArticleMismatch
		}
	}

	comment := &domain.Comment{
		ArticleID: articleID,
		CreatedBy: login,
		ParentID:  parentID,
		Text:      strings.TrimSpace(text),
	}
	if err := s.repo.Create(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func (s *commentService) GetArticleComments(ctx context.Context, articleID int64) ([]domain.Comment, error) {
	if articleID <= 0 {
		return nil, errs.ErrInvalidID
	}
	if _, err := s.articleRepo.GetByID(ctx, articleID); err != nil {
		return nil, err
	}
	comments, err := s.repo.GetByArticleID(ctx, articleID)
	if err != nil {
		return nil, err
	}
	return buildCommentTree(comments), nil
}

func (s *commentService) UpdateComment(ctx context.Context, login string, id int64, text string) (*domain.Comment, error) {
	if strings.TrimSpace(login) == "" || id <= 0 {
		return nil, errs.ErrInvalidID
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errs.ErrInvalidFieldValue
	}
	comment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if comment.CreatedBy != login {
		return nil, errs.ErrAccessDenied
	}
	comment.Text = text
	comment.UpdatedBy = &login
	if err := s.repo.Update(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func (s *commentService) DeleteComment(ctx context.Context, login string, id int64) error {
	if strings.TrimSpace(login) == "" || id <= 0 {
		return errs.ErrInvalidID
	}
	comment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if comment.CreatedBy != login {
		return errs.ErrAccessDenied
	}
	return s.repo.Delete(ctx, id)
}

func buildCommentTree(comments []domain.Comment) []domain.Comment {
	children := make(map[int64][]domain.Comment)
	roots := make([]domain.Comment, 0)
	for _, comment := range comments {
		if comment.ParentID == nil {
			roots = append(roots, comment)
			continue
		}
		children[*comment.ParentID] = append(children[*comment.ParentID], comment)
	}
	var attach func([]domain.Comment) []domain.Comment
	attach = func(items []domain.Comment) []domain.Comment {
		for i := range items {
			items[i].Replies = attach(children[items[i].ID])
		}
		return items
	}
	return attach(roots)
}

func (s *commentService) TurnCommentLike(ctx context.Context, login string, commentID int64) (bool, error) {
if commentID <= 0 {
		return false, errs.ErrInvalidID

	}

	if _, err := s.repo.GetByID(ctx, commentID); err != nil {
		return false, errs.ErrCommentNotFound

	}

	return s.likeRepo.TurnCommentLike(ctx, commentID, login)

}
