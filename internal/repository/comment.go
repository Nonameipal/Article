package repository

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"
	"gorm.io/gorm"
)

type commentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *commentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	return r.db.WithContext(ctx).Omit("Replies").Create(comment).Error
}

func (r *commentRepository) GetByID(ctx context.Context, id int64) (*domain.Comment, error) {
	var comment domain.Comment
	err := r.db.WithContext(ctx).Where("id = ? AND status = ?", id, domain.CommentStatusActive).First(&comment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrCommentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// GetByArticleID отдаёт и удалённые комментарии: они нужны, чтобы не потерять ответы на них.
func (r *commentRepository) GetByArticleID(ctx context.Context, articleID int64) ([]domain.Comment, error) {
	var comments []domain.Comment
	err := r.db.WithContext(ctx).Where("article_id = ?", articleID).
		Order("created_at ASC, id ASC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *commentRepository) Update(ctx context.Context, comment *domain.Comment) error {
	result := r.db.WithContext(ctx).Model(&domain.Comment{}).Where("id = ? AND status = ?", comment.ID, domain.CommentStatusActive).Updates(map[string]interface{}{
		"text":                   comment.Text,
		"updated_by_employee_id": comment.UpdatedBy.EmployeeID,
		"updated_by_login":       comment.UpdatedBy.Login,
		"updated_by_name":        comment.UpdatedBy.Name,
		"updated_at":             gorm.Expr("NOW()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrCommentNotFound
	}
	return nil
}

func (r *commentRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&domain.Comment{}).
		Where("id = ? AND status = ?", id, domain.CommentStatusActive).
		Updates(map[string]interface{}{
			"status":     domain.CommentStatusDeleted,
			"deleted_at": gorm.Expr("NOW()"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrCommentNotFound
	}
	return nil
}
