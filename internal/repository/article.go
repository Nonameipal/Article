package repository

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"
	"gorm.io/gorm"
)

type articleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *articleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) Create(ctx context.Context, article *domain.Article) error {
	return r.db.WithContext(ctx).Omit("Media", "Comments").Create(article).Error
}

func (r *articleRepository) GetByID(ctx context.Context, id int64) (*domain.Article, error) {
	var article domain.Article
	err := r.db.WithContext(ctx).Where("id = ? AND status <> ?", id, domain.ArticleStatusDeleted).First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrArticleNotFound
	}
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.ArticlePreview, error) {
	var articles []domain.ArticlePreview
	err := r.db.WithContext(ctx).Table("articles").
		Where("status <> ?", domain.ArticleStatusDeleted).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) GetByAuthor(ctx context.Context, login string) ([]domain.ArticlePreview, error) {
	var articles []domain.ArticlePreview
	err := r.db.WithContext(ctx).Table("articles").
		Where("created_by = ? AND status <> ?", login, domain.ArticleStatusDeleted).
		Order("created_at DESC").
		Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Search(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, error) {
	var articles []domain.ArticlePreview
	err := r.db.WithContext(ctx).Table("articles").
		Where("(title ILIKE ? OR description ILIKE ?) AND status <> ?", "%"+query+"%", "%"+query+"%", domain.ArticleStatusDeleted).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Update(ctx context.Context, article *domain.Article) error {
	result := r.db.WithContext(ctx).Model(&domain.Article{}).Where("id = ?", article.ID).Updates(map[string]interface{}{
		"updated_by":  article.UpdatedBy,
		"title":       article.Title,
		"description": article.Description,
		"cover_url":   article.CoverURL,
		"text":        article.Text,
		"status":      article.Status,
		"updated_at":  gorm.Expr("NOW()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrArticleNotFound
	}
	return nil
}

func (r *articleRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&domain.Article{}).Where("id = ? AND status <> ?", id, domain.ArticleStatusDeleted).Updates(map[string]interface{}{
		"status":     domain.ArticleStatusDeleted,
		"updated_at": gorm.Expr("NOW()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrArticleNotFound
	}
	return nil
}

func (r *articleRepository) LikeArticle(ctx context.Context, articleID int64, login string) error {
	var like domain.ArticleLike
	result := r.db.WithContext(ctx).Where("article_id = ? AND created_by = ?", articleID, login).Delete(&like)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}

	like = domain.ArticleLike{
		ArticleID: articleID,
		CreatedBy: login,
	}
	return r.db.WithContext(ctx).Create(&like).Error
}
