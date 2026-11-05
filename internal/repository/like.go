package repository

import (
	"context"

	"Post/internal/domain"
	"Post/internal/service/ports"
	"gorm.io/gorm"
)

type likeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) ports.LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) TurnCommentLike(ctx context.Context, commentID int64, login string) (bool, error) {
	var like domain.CommentLike
	result := r.db.WithContext(ctx).Where("comment_id = ? AND created_by = ?", commentID, login).Delete(&like)
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected > 0 {
		return false, nil
	}

	like = domain.CommentLike{
		CommentID: commentID,
		CreatedBy: login,
	}
	if err := r.db.WithContext(ctx).Create(&like).Error; err != nil {
		return false, err
	}
	return true, nil
}
