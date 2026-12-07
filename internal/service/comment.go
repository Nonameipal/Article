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
}

func NewCommentService(repo ports.CommentRepository, articleRepo ports.ArticleRepository) ports.CommentService {
	return &commentService{repo: repo, articleRepo: articleRepo}
}

func (s *commentService) CreateComment(ctx context.Context, author domain.Author, articleID int64, parentID *int64, text string) (*domain.Comment, error) {
	if author.EmployeeID <= 0 || articleID <= 0 {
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
		CreatedBy: author,
		ParentID:  parentID,
		Text:      strings.TrimSpace(text),
		Status:    domain.CommentStatusActive,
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

func (s *commentService) UpdateComment(ctx context.Context, author domain.Author, id int64, text string) (*domain.Comment, error) {
	if author.EmployeeID <= 0 || id <= 0 {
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
	if comment.CreatedBy.EmployeeID != author.EmployeeID {
		return nil, errs.ErrAccessDenied
	}
	comment.Text = text
	comment.UpdatedBy = &author
	if err := s.repo.Update(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// DeleteComment — удаление автором или (asAdmin) администратором. Запись остаётся со статусом deleted.
func (s *commentService) DeleteComment(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error {
	if editor.EmployeeID <= 0 || id <= 0 {
		return errs.ErrInvalidID
	}
	comment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !asAdmin && comment.CreatedBy.EmployeeID != editor.EmployeeID {
		return errs.ErrAccessDenied
	}
	return s.repo.Delete(ctx, id)
}

// buildCommentTree собирает дерево. Удалённый комментарий без видимых ответов не показывается,
// с ответами — остаётся заглушкой (status deleted, текст пустой), чтобы ответы не пропали.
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
		visible := make([]domain.Comment, 0, len(items))
		for _, item := range items {
			item.Replies = attach(children[item.ID])
			if item.Status == domain.CommentStatusDeleted {
				if len(item.Replies) == 0 {
					continue
				}
				item.Text = ""
				item.UpdatedBy = nil
			}
			visible = append(visible, item)
		}
		return visible
	}
	return attach(roots)
}
