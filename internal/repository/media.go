package repository

import (
	"context"

	"Post/internal/domain"
	"gorm.io/gorm"
)

type mediaRepository struct {
	db *gorm.DB
}

func NewMediaRepository(db *gorm.DB) *mediaRepository {
	return &mediaRepository{db: db}
}

func (r *mediaRepository) CreateMany(ctx context.Context, media []domain.Media) ([]domain.Media, error) {
	if len(media) == 0 {
		return media, nil
	}
	err := r.db.WithContext(ctx).Create(&media).Error
	if err != nil {
		return nil, err
	}
	return media, nil
}

func (r *mediaRepository) GetByArticleID(ctx context.Context, articleID int64) ([]domain.Media, error) {
	var result []domain.Media
	err := r.db.WithContext(ctx).Where("article_id = ? AND deleted_at IS NULL", articleID).
		Order("sort_order ASC, id ASC").
		Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *mediaRepository) DeleteByArticleID(ctx context.Context, articleID int64) error {
	return r.db.WithContext(ctx).Model(&domain.Media{}).Where("article_id = ? AND deleted_at IS NULL", articleID).Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *mediaRepository) DeleteByTypeAndArticleID(ctx context.Context, articleID int64, mediaType string) error {
	return r.db.WithContext(ctx).Model(&domain.Media{}).Where("article_id = ? AND type = ? AND deleted_at IS NULL", articleID, mediaType).Update("deleted_at", gorm.Expr("NOW()")).Error
}
