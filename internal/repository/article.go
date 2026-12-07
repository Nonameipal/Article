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

// List — лента опубликованных статей, новые сверху. query (если не пустой) ищет по заголовку и описанию.
// total — сколько всего статей подходит под фильтр, для подсчёта страниц.
func (r *articleRepository) List(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, int64, error) {
	filter := func(db *gorm.DB) *gorm.DB {
		db = db.Table("articles").Where("status <> ?", domain.ArticleStatusDeleted)
		if query != "" {
			pattern := "%" + query + "%"
			db = db.Where("title ILIKE ? OR description ILIKE ?", pattern, pattern)
		}
		return db
	}

	var total int64
	if err := r.db.WithContext(ctx).Scopes(filter).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	articles := make([]domain.ArticlePreview, 0, limit)
	err := r.db.WithContext(ctx).Scopes(filter).
		Order("created_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}
	return articles, total, nil
}

func (r *articleRepository) GetByAuthor(ctx context.Context, employeeID int64) ([]domain.ArticlePreview, error) {
	var articles []domain.ArticlePreview
	err := r.db.WithContext(ctx).Table("articles").
		Where("created_by_employee_id = ? AND status <> ?", employeeID, domain.ArticleStatusDeleted).
		Order("created_at DESC").
		Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Update(ctx context.Context, article *domain.Article) error {
	result := r.db.WithContext(ctx).Model(&domain.Article{}).Where("id = ?", article.ID).Updates(map[string]interface{}{
		"updated_by_employee_id": article.UpdatedBy.EmployeeID,
		"updated_by_login":       article.UpdatedBy.Login,
		"updated_by_name":        article.UpdatedBy.Name,
		"title":                  article.Title,
		"description":            article.Description,
		"cover_url":              article.CoverURL,
		"text":                   article.Text,
		"status":                 article.Status,
		"updated_at":             gorm.Expr("NOW()"),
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
